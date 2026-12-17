package engine

import (
	"crypto/sha256"
	"debug/buildinfo"
	"fmt"
	"go/version"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
)

// goKeyTypes are the key types rclone's SSH library (golang.org/x/crypto/ssh)
// can parse in a known_hosts file.
var goKeyTypes = map[string]bool{
	"ssh-rsa":                            true,
	"ssh-dss":                            true,
	"ssh-ed25519":                        true,
	"ecdsa-sha2-nistp256":                true,
	"ecdsa-sha2-nistp384":                true,
	"ecdsa-sha2-nistp521":                true,
	"sk-ecdsa-sha2-nistp256@openssh.com": true,
	"sk-ssh-ed25519@openssh.com":         true,
}

const keyTypeMLDSA44Ed25519 = "ssh-mldsa44-ed25519"

// readableKeyTypes are the key types the given rclone binary can parse, going
// by the Go and x/crypto versions it was built with. If those cannot be read,
// only the types every build knows are allowed.
func readableKeyTypes(rclone string) map[string]bool {
	info, err := buildinfo.ReadFile(rclone)
	if err != nil {
		return goKeyTypes
	}
	return keyTypesFor(info)
}

func keyTypesFor(info *debug.BuildInfo) map[string]bool {
	types := make(map[string]bool, len(goKeyTypes)+1)
	for t := range goKeyTypes {
		types[t] = true
	}
	// ML-DSA needs both: x/crypto 0.60 built with Go 1.26 still rejects it.
	if version.Compare(info.GoVersion, "go1.27") < 0 {
		return types
	}
	for _, dep := range info.Deps {
		if dep.Path != "golang.org/x/crypto" {
			continue
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}
		var major, minor int
		parts := strings.SplitN(strings.TrimPrefix(dep.Version, "v"), ".", 3)
		if len(parts) == 3 {
			major, _ = strconv.Atoi(parts[0])
			minor, _ = strconv.Atoi(parts[1])
		}
		if major > 0 || minor >= 60 {
			types[keyTypeMLDSA44Ed25519] = true
		}
	}
	return types
}

// usableKnownHosts returns a known_hosts file rclone can read. rclone rejects
// the whole file over a single key type it does not know, and OpenSSH records
// newer types by itself (ssh-mldsa44-ed25519, for one), for any host. When path
// has such lines, a copy without them is written to dir and returned; otherwise
// path itself is. The original is never modified.
func usableKnownHosts(path, dir string, readable map[string]bool) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("known_hosts file: %w", err)
	}
	var kept []string
	dropped := false
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		typeAt := 1
		if len(f) > 0 && strings.HasPrefix(f[0], "@") {
			typeAt = 2
		}
		if len(f) > typeAt && !strings.HasPrefix(f[0], "#") && !readable[f[typeAt]] {
			dropped = true
			continue
		}
		kept = append(kept, line)
	}
	if !dropped {
		return path, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(path))
	dst := filepath.Join(dir, fmt.Sprintf("known_hosts-%x", sum[:6]))
	// Written aside and renamed, so a job starting at the same time never
	// reads half a file.
	tmp, err := os.CreateTemp(dir, "known_hosts-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(strings.Join(kept, "\n"))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), dst)
	}
	if err != nil {
		return "", fmt.Errorf("writing filtered known_hosts: %w", err)
	}
	return dst, nil
}
