package engine

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
)

func TestUsableKnownHosts(t *testing.T) {
	good := "# a comment\n\nbox ssh-ed25519 AAAA\n|1|salt|hash ssh-rsa AAAA\n@cert-authority *.test ecdsa-sha2-nistp256 AAAA\n"
	bad := "nas ssh-mldsa44-ed25519 AAAA\n@revoked nas future-key AAAA\n"
	write := func(content string) string {
		p := filepath.Join(t.TempDir(), "known_hosts")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	p := write(good)
	if got, err := usableKnownHosts(p, t.TempDir(), goKeyTypes); err != nil || got != p {
		t.Fatalf("parseable file: got %q, %v, want the original path", got, err)
	}

	p = write(good + bad)
	got, err := usableKnownHosts(p, t.TempDir(), goKeyTypes)
	if err != nil || got == p {
		t.Fatalf("got %q, %v, want a filtered copy", got, err)
	}
	if b, _ := os.ReadFile(got); string(b) != good {
		t.Errorf("filtered copy = %q, want %q", b, good)
	}
	if b, _ := os.ReadFile(p); string(b) != good+bad {
		t.Error("the original file was modified")
	}
}

func TestKeyTypesFor(t *testing.T) {
	tests := []struct {
		goVersion, crypto string
		mldsa             bool
	}{
		{"go1.27.5-X:nodwarf5", "v0.58.0", false},
		{"go1.27.5", "v0.59.0", false},
		{"go1.26.5", "v0.60.0", false},
		{"go1.27.0", "v0.60.0", true},
		{"go1.28.1", "v0.61.1-0.20270101000000-abcdefabcdef", true},
		{"go1.27.0", "", false},
	}
	for _, tt := range tests {
		info := &debug.BuildInfo{GoVersion: tt.goVersion, Deps: []*debug.Module{{Path: "golang.org/x/crypto", Version: tt.crypto}}}
		got := keyTypesFor(info)
		if got[keyTypeMLDSA44Ed25519] != tt.mldsa || !got["ssh-ed25519"] {
			t.Errorf("%s, x/crypto %q: mldsa = %v, want %v", tt.goVersion, tt.crypto, got[keyTypeMLDSA44Ed25519], tt.mldsa)
		}
	}
}
