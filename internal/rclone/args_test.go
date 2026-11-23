package rclone

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/WentTheFox/FoxCloud/internal/config"
)

var now = time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)

func TestArgs(t *testing.T) {
	base := config.Job{LocalPath: "/data", BackupDir: "/data.bak", MaxDelete: 5, MaxDeletePercent: 20, FilterFile: "/f.txt"}
	tail := []string{"--create-empty-src-dirs", "--stats", "1m", "-v", "--filter-from", "/f.txt"}
	// Bisync's own filter flag lets rclone notice when the file changes.
	bisyncTail := []string{"--create-empty-src-dirs", "--stats", "1m", "-v", "--filters-file", "/f.txt"}

	tests := []struct {
		name string
		role string
		opts Options
		want []string
	}{
		{"push", config.RolePush, Options{Now: now},
			append([]string{"sync", "/data", "foxcrypt:", "--max-delete", "5"}, tail...)},
		{"pull", config.RolePull, Options{Now: now},
			append([]string{"copy", "foxcrypt:", "/data", "--update", "--backup-dir", "/data.bak", "--suffix", ".20261030-120000"}, tail...)},
		{"bisync", config.RoleBisync, Options{Now: now},
			append([]string{"bisync", "foxcrypt:", "/data", "--resilient", "--recover", "--max-lock", "2m",
				"--conflict-resolve", "newer", "--max-delete", "20", "--backup-dir2", "/data.bak"}, bisyncTail...)},
		{"bisync resync", config.RoleBisync, Options{Now: now, Resync: true},
			append([]string{"bisync", "foxcrypt:", "/data", "--resilient", "--recover", "--max-lock", "2m",
				"--conflict-resolve", "newer", "--max-delete", "20", "--backup-dir2", "/data.bak",
				"--resync", "--resync-mode", "newer"}, bisyncTail...)},
		// rclone sync has no --force; its limit is lifted with -1. A dry run lifts it too, to list everything.
		{"push dry run", config.RolePush, Options{Now: now, DryRun: true},
			append([]string{"sync", "/data", "foxcrypt:", "--max-delete", "-1"}, append(tail, "--dry-run")...)},
		{"push force", config.RolePush, Options{Now: now, Force: true},
			append([]string{"sync", "/data", "foxcrypt:", "--max-delete", "-1"}, tail...)},
		{"bisync force", config.RoleBisync, Options{Now: now, Force: true},
			append([]string{"bisync", "foxcrypt:", "/data", "--resilient", "--recover", "--max-lock", "2m",
				"--conflict-resolve", "newer", "--max-delete", "100", "--backup-dir2", "/data.bak", "--force"}, bisyncTail...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := base
			j.Role = tt.role
			got, err := Args(j, tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Args() =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestArgsRejectsMount(t *testing.T) {
	if _, err := Args(config.Job{Role: config.RoleMount}, Options{Now: now}); err == nil {
		t.Error("expected an error for the mount role")
	}
}

func TestCryptRemote(t *testing.T) {
	if got := CryptRemote("/photos/"); got != "foxcrypt:photos" {
		t.Errorf("got %q", got)
	}
}

func TestMountArgs(t *testing.T) {
	j := config.Job{Name: "cloud", Role: config.RoleMount, MountPoint: "X:", RemotePath: "/photos", CacheMaxSize: "100G", FilterFile: "/f.txt"}
	got, err := MountArgs(j)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"mount", "foxcrypt:photos", "X:", "--vfs-cache-mode", "full", "-v",
		"--vfs-cache-max-size", "100G", "--filter-from", "/f.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MountArgs() =\n%v\nwant\n%v", got, want)
	}

	j.CacheMode = "writes"
	got, _ = MountArgs(j)
	if got[4] != "writes" {
		t.Errorf("cache mode = %q, want writes", got[4])
	}
	if _, err := MountArgs(config.Job{Role: config.RolePush}); err == nil {
		t.Error("a push job must not produce mount args")
	}
}

func TestMirrorArgsCopyTheRawTree(t *testing.T) {
	j := config.Job{Role: config.RoleMirror, RemotePath: "/foxcloud-b/", LocalPath: "/bak", BackupDir: "/bak.old", MaxDelete: 5}
	got, err := Args(j, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sync", "foxsftp:foxcloud-b", "/bak", "--max-delete", "5", "--backup-dir", "/bak.old",
		"--suffix", ".20261030-120000", "--create-empty-src-dirs", "--stats", "1m", "-v"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Args() =\n%v\nwant\n%v", got, want)
	}
}

func TestEnvWithoutPasswordHasNoCryptRemote(t *testing.T) {
	c := &config.Config{Remote: config.Remote{Host: "h", Port: 22, User: "u", Path: "/b"}}
	for _, kv := range Env(c, "", "") {
		if strings.Contains(kv, "FOXCRYPT") {
			t.Errorf("crypt remote defined without a key: %s", kv)
		}
	}
	var crypt bool
	for _, kv := range Env(c, "pw", "") {
		crypt = crypt || kv == "RCLONE_CONFIG_FOXCRYPT_REMOTE=foxsftp:b"
	}
	if !crypt {
		t.Error("crypt remote should point at the sftp path")
	}
}
