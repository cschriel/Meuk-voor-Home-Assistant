// SPDX-License-Identifier: AGPL-3.0-only
// This test binary is built only in CI and is never part of the production image.
package main

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func must(ok bool, label string) {
	if !ok {
		fmt.Fprintln(os.Stderr, "FAIL:", label)
		os.Exit(1)
	}
}

func main() {
	must(os.Getuid() == 65532, "must run as the agent UID")
	label, err := os.ReadFile("/proc/self/attr/current")
	must(err == nil && strings.Contains(string(label), "solidping_agent (enforce)"), "profile is enforcing")
	_, err = os.ReadFile("/data/options.json")
	must(errors.Is(err, os.ErrPermission), "agent may not read root-owned options")
	_, err = os.ReadFile("/outside/sentinel")
	must(errors.Is(err, os.ErrPermission), "file outside allowlist cannot be read")
	err = os.WriteFile("/outside/should-not-write", []byte("test"), 0600)
	must(errors.Is(err, os.ErrPermission), "file outside allowlist cannot be written")
	err = os.WriteFile("/data/agent/probe", []byte("test"), 0600)
	must(err == nil, "agent may write its private state")
	must(os.Remove("/data/agent/probe") == nil, "agent may remove its own state file")

	_, err = os.ReadFile("/etc/resolv.conf")
	must(err == nil, "DNS resolver configuration remains readable")
	pool, err := x509.SystemCertPool()
	must(err == nil && pool != nil, "TLS CA store remains accessible")

	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	must(err == nil, "TCP listener")
	defer tcp.Close()
	conn, err := net.DialTimeout("tcp4", tcp.Addr().String(), 2*time.Second)
	must(err == nil, "TCP connection")
	conn.Close()

	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	must(err == nil, "UDP socket")
	defer udp.Close()
	client, err := net.DialTimeout("udp4", udp.LocalAddr().String(), 2*time.Second)
	must(err == nil, "UDP connection")
	defer client.Close()
	_, err = client.Write([]byte("ok"))
	must(err == nil, "UDP send")
	udp.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 2)
	n, _, err := udp.ReadFrom(buf)
	must(err == nil && n == 2 && string(buf) == "ok", "UDP receive")
	fmt.Println("AppArmor confinement, state writes, DNS/TLS configuration, TCP and UDP passed")
}
