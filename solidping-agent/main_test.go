// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `{"server_url":"https://solidping.io/","agent_name":"Home Assistant","allowed_networks":"public, 192.0.2.0/24","enrollment_token":"spe_dummy"}`

func TestParseAndEnv(t *testing.T) {
	o, err := parseOptions(strings.NewReader(good))
	if err != nil {
		t.Fatal(err)
	}
	if o.ServerURL != "https://solidping.io" || o.AllowedNetworks != "public,192.0.2.0/24" {
		t.Fatal("unexpected normalized options")
	}
	t.Setenv("SUPERVISOR_TOKEN", "should-not-pass")
	t.Setenv("SP_NODE_ROLE", "all")
	newEnv := strings.Join(envFor(o, "/data/agent", false), "\n")
	for _, v := range []string{"SP_NODE_ROLE=agent", "SP_AGENT_ENROLLMENT_TOKEN=spe_dummy", "SP_AGENT_KEYS_FILE=/data/agent/agent-keys.json", "SP_AGENT_DISCOVERY_ENABLED=false", "SP_AGENT_IGNORE_VERSION_DRIFT=true", "SP_EGRESS_ALLOW_PRIVATE=false"} {
		if !strings.Contains(newEnv, v) {
			t.Fatalf("missing env: %s", v)
		}
	}
	if strings.Contains(newEnv, "should-not-pass") || strings.Contains(newEnv, "SP_NODE_ROLE=all") {
		t.Fatal("untrusted inherited environment")
	}
	if strings.Contains(strings.Join(envFor(o, "/data/agent", true), "\n"), "spe_dummy") {
		t.Fatal("enrollment token reused after enrollment")
	}
}

func TestRejectInvalidOptionsWithoutEcho(t *testing.T) {
	for _, raw := range []string{
		strings.Replace(good, "https://solidping.io/", "http://solidping.io/", 1),
		strings.Replace(good, "https://solidping.io/", "https://secret:secret@solidping.io/", 1),
		strings.Replace(good, "https://solidping.io/", "https://solidping.io/path", 1),
		strings.Replace(good, "spe_dummy", "private-value", 1),
		strings.Replace(good, "public, 192.0.2.0/24", "192.0.2.1/24", 1),
		strings.Replace(good, "public, 192.0.2.0/24", "all, private", 1),
		strings.Replace(good, "public, 192.0.2.0/24", "", 1),
		strings.Replace(good, "Home Assistant", "", 1),
		good + " {}",
		strings.Replace(good, "{", `{"extra":"private-value",`, 1),
		strings.Repeat("x", 65537),
	} {
		_, err := parseOptions(strings.NewReader(raw))
		if err == nil || strings.Contains(err.Error(), "private-value") || strings.Contains(err.Error(), "secret:secret") {
			t.Fatalf("did not fail safely: %v", err)
		}
	}
}

func TestNetworkModes(t *testing.T) {
	for _, s := range []string{"public", "private", "all", "2001:db8::/32", "public,192.0.2.0/24"} {
		got, err := normalizeNetworks(s)
		if err != nil || got != s {
			t.Fatalf("%s: %s %v", s, got, err)
		}
	}
	for _, s := range []string{"", "public,", "all,public", "0.0.0.1/0", "bogus", ",private", "2001:db8::1/32"} {
		if _, err := normalizeNetworks(s); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestIdentityRejectsSymlinkAndWeakPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "identity")
	if enrolled, err := checkIdentity(path); enrolled || err != nil {
		t.Fatal("missing identity should not imply enrollment")
	}
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("dummy"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := checkIdentity(target); err == nil {
		t.Fatal("accepted permissive identity")
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := checkIdentity(path); err == nil {
		t.Fatal("accepted linked identity")
	}
}

func TestPrepareStateRootOwned(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root in the disposable builder container")
	}
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	o, err := parseOptions(strings.NewReader(good))
	if err != nil {
		t.Fatal(err)
	}
	state, enrolled, err := prepareState(root, o)
	if enrolled || err != nil {
		t.Fatalf("first start: %v %v", enrolled, err)
	}
	key := filepath.Join(state, "agent-keys.json")
	if err := os.WriteFile(key, []byte("synthetic identity, only tests file handling"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(key, agentUID, agentGID); err != nil {
		t.Fatal(err)
	}
	o.EnrollmentToken = ""
	sameState, enrolled, err := prepareState(root, o)
	if !enrolled || err != nil || sameState != state {
		t.Fatalf("restart: %v %v", enrolled, err)
	}
	o.ServerURL = "https://different.invalid"
	if _, _, err := prepareState(root, o); err == nil {
		t.Fatal("accepted server change with existing identity")
	}
}

func TestClearedAndOmittedEnrollmentToken(t *testing.T) {
	for _, raw := range []string{
		strings.Replace(good, "spe_dummy", "", 1),
		strings.Replace(good, `,"enrollment_token":"spe_dummy"`, "", 1),
	} {
		o, err := parseOptions(strings.NewReader(raw))
		if err != nil || o.EnrollmentToken != "" {
			t.Fatal("empty or omitted enrollment token is not accepted")
		}
		if strings.Contains(strings.Join(envFor(o, "/data/agent", true), "\n"), "SP_AGENT_ENROLLMENT_TOKEN") {
			t.Fatal("empty enrollment token must not be sent on reconnect")
		}
	}
}
