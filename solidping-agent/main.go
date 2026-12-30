// SPDX-License-Identifier: AGPL-3.0-only
// The Home Assistant Supervisor writes JSON options before starting each app.
// This launcher reads them, prepares an isolated state directory, and execs
// the unmodified upstream agent as its normal non-root user.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode"
)

const agentUID = 65532
const agentGID = 65532
const dataRoot = "/data"
const agentBinary = "/app/solidping"

var tokenPattern = regexp.MustCompile(`^spe_[a-zA-Z0-9_-]+$`)

type options struct {
	ServerURL       string `json:"server_url"`
	AgentName       string `json:"agent_name"`
	EnrollmentToken string `json:"enrollment_token"`
	AllowedNetworks string `json:"allowed_networks"`
}

func parseOptions(r io.Reader) (options, error) {
	var o options
	// Read one bounded JSON document, rejecting extra or unknown fields.
	raw, err := io.ReadAll(io.LimitReader(r, 65537))
	if err != nil || len(raw) > 65536 {
		return o, errors.New("cannot read application options")
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	if err := d.Decode(&o); err != nil || d.Decode(new(any)) != io.EOF {
		return o, errors.New("invalid application options JSON")
	}
	u, err := url.Parse(strings.TrimSpace(o.ServerURL))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" ||
		(u.Path != "" && u.Path != "/") {
		return o, errors.New("server_url must be a trusted HTTPS origin, without credentials, path or query")
	}
	o.ServerURL = "https://" + u.Host
	o.AgentName = strings.TrimSpace(o.AgentName)
	if o.AgentName == "" || len([]rune(o.AgentName)) > 80 || strings.ContainsFunc(o.AgentName, unicode.IsControl) {
		return o, errors.New("agent_name must contain 1–80 printable characters")
	}
	o.EnrollmentToken = strings.TrimSpace(o.EnrollmentToken)
	if o.EnrollmentToken != "" && !tokenPattern.MatchString(o.EnrollmentToken) {
		return o, errors.New("invalid enrollment token format")
	}
	o.AllowedNetworks, err = normalizeNetworks(o.AllowedNetworks)
	if err != nil {
		return o, err
	}
	return o, nil
}

func normalizeNetworks(raw string) (string, error) {
	parts := strings.Split(raw, ",")
	if len(raw) > 2048 || len(parts) > 100 {
		return "", errors.New("allowed_networks is too long")
	}
	for i, entry := range parts {
		entry = strings.TrimSpace(entry)
		parts[i] = entry
		switch entry {
		case "public", "private":
		case "all":
			if len(parts) != 1 {
				return "", errors.New("all cannot be combined with other networks")
			}
		default:
			p, err := netip.ParsePrefix(entry)
			if err != nil || p != p.Masked() {
				return "", errors.New("allowed_networks requires public, private, all, or canonical CIDR prefixes")
			}
		}
	}
	return strings.Join(parts, ","), nil
}

func readOptions(path string) (options, error) {
	f, err := os.Open(path)
	if err != nil {
		return options{}, errors.New("cannot open Supervisor options")
	}
	defer f.Close()
	return parseOptions(f)
}

func envFor(o options, statePath string, enrolled bool) []string {
	env := []string{
		"SP_NODE_ROLE=agent",
		"SP_AGENT_SERVER_URL=" + o.ServerURL,
		"SP_AGENT_NAME=" + o.AgentName,
		"SP_AGENT_ALLOWED_NETWORKS=" + o.AllowedNetworks,
		"SP_AGENT_KEYS_FILE=" + filepath.Join(statePath, "agent-keys.json"),
		"SP_AGENT_DISCOVERY_ENABLED=false",
		"SP_AGENT_CHECK_DISCOVERY_ENABLED=false",
		// Explicit LAN CIDRs still work, but own-host check types are refused.
		"SP_EGRESS_ALLOW_PRIVATE=false",
		// The package manager, not the server, owns image updates.
		"SP_AGENT_SELF_UPDATE=false",
		"SP_AGENT_IGNORE_VERSION_DRIFT=true",
		"SP_RUNS_IN_IMAGE=true",
		"SP_DB_TYPE=sqlite",
		"SP_DB_DIR=" + statePath,
		"SP_FILESTORAGE_LOCAL_ROOT=" + filepath.Join(statePath, "files"),
		"HOME=" + statePath,
	}
	if !enrolled && o.EnrollmentToken != "" {
		env = append(env, "SP_AGENT_ENROLLMENT_TOKEN="+o.EnrollmentToken)
	}
	return env
}

func checkDir(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("invalid application data directory")
	}
	return info, nil
}

func checkIdentity(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Mode().Perm()&0077 != 0 {
		return false, errors.New("stored identity is empty, unsafe or unreadable; restore a valid backup or revoke and reinstall")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != agentUID || stat.Nlink != 1 {
		return false, errors.New("unexpected ownership of stored identity")
	}
	return true, nil
}

func prepareState(root string, o options) (string, bool, error) {
	info, err := checkDir(root)
	if err != nil {
		return "", false, err
	}
	// The Supervisor's mount is root-owned, and must not be writable by the
	// unprivileged agent. Allow traversal to the agent's own child only.
	stat := info.Sys().(*syscall.Stat_t)
	if stat.Uid != 0 || info.Mode().Perm()&0022 != 0 {
		return "", false, errors.New("application data root must be protected and root-owned")
	}
	if info.Mode().Perm()&0001 == 0 && (stat.Gid != agentGID || info.Mode().Perm()&0010 == 0) {
		if err := os.Chown(root, 0, agentGID); err != nil {
			return "", false, errors.New("cannot prepare application data root")
		}
		if err := os.Chmod(root, info.Mode().Perm()|0010); err != nil {
			return "", false, errors.New("cannot permit traversal to agent state")
		}
	}
	state := filepath.Join(root, "agent")
	if err := os.Mkdir(state, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", false, errors.New("cannot create agent state directory")
	}
	if _, err := checkDir(state); err != nil {
		return "", false, err
	}
	if err := os.Chown(state, agentUID, agentGID); err != nil {
		return "", false, errors.New("cannot set agent state ownership")
	}
	if err := os.Chmod(state, 0700); err != nil {
		return "", false, errors.New("cannot protect agent state")
	}
	enrolled, err := checkIdentity(filepath.Join(state, "agent-keys.json"))
	if err != nil {
		return "", false, err
	}
	// Avoid silently sending an existing identity to a different server.
	originPath := filepath.Join(root, "agent-server")
	if enrolled {
		originInfo, err := os.Lstat(originPath)
		if err != nil || !originInfo.Mode().IsRegular() || originInfo.Mode().Perm()&0077 != 0 {
			return "", false, errors.New("missing or unsafe saved server binding")
		}
		origin, err := os.ReadFile(originPath)
		if err != nil || string(origin) != o.ServerURL {
			return "", false, errors.New("server URL differs from saved identity; revoke and reinstall, or restore matching backup")
		}
	} else {
		if o.EnrollmentToken == "" {
			return "", false, errors.New("set the one-time enrollment token in the Configuration tab, then start the app")
		}
		f, err := os.CreateTemp(root, ".agent-server-*")
		if err != nil {
			return "", false, errors.New("cannot save server binding")
		}
		defer os.Remove(f.Name())
		_, writeErr := f.WriteString(o.ServerURL)
		closeErr := f.Close()
		if writeErr != nil || closeErr != nil || os.Rename(f.Name(), originPath) != nil {
			return "", false, errors.New("cannot save server binding")
		}
	}
	return state, enrolled, nil
}

func dropPrivileges() error {
	if err := syscall.Setgroups([]int{}); err != nil {
		return err
	}
	if err := syscall.Setgid(agentGID); err != nil {
		return err
	}
	if err := syscall.Setuid(agentUID); err != nil {
		return err
	}
	if os.Geteuid() != agentUID || os.Getegid() != agentGID || os.Getuid() != agentUID {
		return errors.New("privilege drop failed")
	}
	return nil
}

func run() error {
	o, err := readOptions(filepath.Join(dataRoot, "options.json"))
	if err != nil {
		return err
	}
	state, enrolled, err := prepareState(dataRoot, o)
	if err != nil {
		return err
	}
	if err := dropPrivileges(); err != nil {
		return errors.New("cannot drop root privileges; stopping safely")
	}
	if err := os.Chdir(state); err != nil {
		return errors.New("agent cannot enter its state directory")
	}
	// Do not inherit SUPERVISOR_TOKEN, deployment environment secrets, or
	// runtime flags. Exec gives the upstream process normal signal handling.
	fmt.Println("Starting SolidPing in agent-only mode as an unprivileged user.")
	if err := syscall.Exec(agentBinary, []string{agentBinary, "serve"}, envFor(o, state, enrolled)); err != nil {
		return errors.New("could not execute upstream SolidPing")
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "SolidPing Agent:", err)
		os.Exit(1)
	}
}
