package proxypool

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// The host a request would go through, with the login that belongs to it.
func TestNormalizeFindsTheHostByItsPort(t *testing.T) {
	tests := []struct{ raw, host, user, pass string }{
		{"gw.example.com:8000:alice:hunter2", "gw.example.com:8000", "alice", "hunter2"},
		{"alice:hunter2:gw.example.com:8000", "gw.example.com:8000", "alice", "hunter2"},
		{"alice:p@ss/1:gw.example.com:8000", "gw.example.com:8000", "alice", "p@ss/1"},
		{"alice:70000:gw.example.com:8000", "gw.example.com:8000", "alice", "70000"},
		{"alice:hun:ter2@gw.example.com:8000", "gw.example.com:8000", "alice", "hun:ter2"},
		{"alice:h:un:ter2@gw.example.com:8000", "gw.example.com:8000", "alice", "h:un:ter2"},
		{"alice:hunter2@[2001:db8::1]:8000", "[2001:db8::1]:8000", "alice", "hunter2"},
		{"alice:hunter2@[2001:db8::1]", "[2001:db8::1]", "alice", "hunter2"},
		{"alice:hunter2@gw.example.com", "gw.example.com", "alice", "hunter2"},
		// Both fields could be the port, and the documented form wins.
		{"gw.example.com:8000:alice:1234", "gw.example.com:8000", "alice", "1234"},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got := proxyURL(t, tt.raw)
			pass, _ := got.User.Password()
			if got.Host != tt.host || got.User.Username() != tt.user || pass != tt.pass {
				t.Errorf("got host %q user %q pass %q, want %q %q %q",
					got.Host, got.User.Username(), pass, tt.host, tt.user, tt.pass)
			}
		})
	}
}

// Without a port to go by, part of the login would become the host, and the
// host is what gets logged.
func TestNormalizeRejectsAHostWithoutAPort(t *testing.T) {
	for _, raw := range []string{
		"alice:hunter2",
		"alice:hunter2:gw.example.com:port",
		"gw.example.com:8000@alice:hunter2",
		"gw.example.com:8000:alice:x:y@hunter2",
		"gw.example.com:0",
		"gw.example.com:65536",
		"gw.example.com:+80",
	} {
		got, err := Normalize(raw)
		if err == nil {
			t.Errorf("Normalize(%q) = %q, logged as %q, want an error", raw, got, Proxy{URL: got})
		} else if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("the password is in the error: %v", err)
		}
	}
}

func proxyURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := Normalize(raw)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := Proxy{URL: u}.Transport()
	if err != nil {
		t.Fatal(err)
	}
	got, err := tr.Proxy(&http.Request{})
	if err != nil {
		t.Fatal(err)
	}
	return got
}
