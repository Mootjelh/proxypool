package proxypool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every address here carries the password "hunter2", and none of them may put
// it in an error.
func TestErrorsDoNotCarryCredentials(t *testing.T) {
	const tooManyFields = "gw.example.com:8000:user:hunter2:x"

	list := filepath.Join(t.TempDir(), "proxies.txt")
	if err := os.WriteFile(list, []byte("a.example.com:1\n"+tooManyFields+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	transport := func(raw string) func() error {
		return func() error {
			_, err := Proxy{URL: raw}.Transport()
			return err
		}
	}

	tests := []struct {
		name string
		call func() error
	}{
		{"Normalize, five fields", func() error { _, err := Normalize(tooManyFields); return err }},
		{"Normalize, three fields", func() error { _, err := Normalize("gw.example.com:user:hunter2"); return err }},
		{"Load", func() error { _, err := Load(list); return err }},
		{"Add", func() error { _, err := New(nil).Add(tooManyFields); return err }},
		{"Replace", func() error { return New(nil).Replace([]string{tooManyFields}) }},
		{"Transport, bad port", transport("http://user:hunter2@gw.example.com:80a")},
		{"Transport, bad escape", transport("http://user:hunter2%zz@gw.example.com:8000")},
		{"Transport, slash in password", transport("http://user:hunter2/x@gw.example.com:8000")},
		{"Transport, credentials after the port", transport("http://gw.example.com:8000:user:hunter2")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("the password is in the error: %v", err)
			}
		})
	}
}

// With the entry itself gone from the message, the line number is what finds it.
func TestLoadErrorNamesTheLine(t *testing.T) {
	list := filepath.Join(t.TempDir(), "proxies.txt")
	if err := os.WriteFile(list, []byte("a:1\n\n# note\na:b:c:d:e\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(list)
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Errorf("want an error naming line 4, got %v", err)
	}
}

func TestMaskCutsWhatFollowsThePort(t *testing.T) {
	tests := []struct{ in, want string }{
		{"http://gw.example.com:8000:user:hunter2", "gw.example.com:8000"},
		{"gw.example.com:8000:user:hunter2", "gw.example.com:8000"},
		{"http://[2001:db8::1]:8000:user:hunter2", "[2001:db8::1]:8000"},
		{"http://user:hunter2@[2001:db8::1]:8000", "[2001:db8::1]:8000"},
		{"http://[2001:db8::1]", "[2001:db8::1]"},
		{"http://gw.example.com:8000", "gw.example.com:8000"},
		{"gw.example.com", "gw.example.com"},
	}
	for _, tt := range tests {
		if got := Mask(tt.in); got != tt.want {
			t.Errorf("Mask(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
