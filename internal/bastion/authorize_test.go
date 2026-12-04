package bastion

import (
	"net"
	"testing"

	"golang.org/x/crypto/ssh"
)

func certWithSource(t *testing.T, spec string) *ssh.Certificate {
	t.Helper()
	return &ssh.Certificate{
		Permissions: ssh.Permissions{
			CriticalOptions: map[string]string{"source-address": spec},
		},
	}
}

func TestSourceAllowedSingleCIDR(t *testing.T) {
	cert := certWithSource(t, "10.20.0.0/16")
	if !sourceAllowed(cert, mustIP(t, "10.20.7.9")) {
		t.Fatalf("address inside the configured CIDR was rejected")
	}
	if sourceAllowed(cert, mustIP(t, "10.21.0.1")) {
		t.Fatalf("address outside the configured CIDR was accepted")
	}
}

func mustIP(t *testing.T, s string) net.IP {
	t.Helper()
	ip := net.ParseIP(s)
	if ip == nil {
		t.Fatalf("parse %q", s)
	}
	return ip
}
