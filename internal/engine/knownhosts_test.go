package engine

import (
	"os"
	"path/filepath"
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
	if got, err := usableKnownHosts(p, t.TempDir()); err != nil || got != p {
		t.Fatalf("parseable file: got %q, %v, want the original path", got, err)
	}

	p = write(good + bad)
	got, err := usableKnownHosts(p, t.TempDir())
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
