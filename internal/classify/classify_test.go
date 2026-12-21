package classify

import "testing"

func TestClassify(t *testing.T) {
	tests := []struct {
		name   string
		output string
		kind   Kind
		pause  bool
	}{
		{"windows permissions", "ERROR : a.txt: Failed to copy: failed to open source object: Access is denied.", KindPermissions, false},
		{"unix permissions", "open /x: permission denied", KindPermissions, false},
		{"auth", "ssh: handshake failed: ssh: unable to authenticate", KindAuth, false},
		{"known_hosts", `couldn't parse known_hosts_file: knownhosts: /h/.ssh/known_hosts:25: ssh: unknown key algorithm: ssh-mldsa44-ed25519`, KindKnownHosts, false},
		{"network", "dial tcp: i/o timeout", KindNetwork, false},
		{"delete limit", "Safety abort: too many deletes (>5)", KindTooManyDel, true},
		{"case clash", "files differ only by case", KindCaseClash, true},
		{"name too long", `Failed to copy: Update Create failed: sftp: "Bad message" (SSH_FX_BAD_MESSAGE)`, KindNameTooLong, false},
		{"resync", "Bisync critical error: must run --resync", KindNeedsResync, false},
		{"rclone gone", `rclone could not be started: fork/exec C:\x\rclone.exe: The system cannot find the path specified.`, KindNoRclone, false},
		{"rclone blocked", "rclone could not be started: fork/exec /x/rclone: permission denied", KindNoRclone, false},
		{"unknown", "something odd", KindUnknown, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Classify(tt.output)
			if got.Kind != tt.kind || got.Pause != tt.pause {
				t.Errorf("Classify() = {%s pause=%v}, want {%s pause=%v}", got.Kind, got.Pause, tt.kind, tt.pause)
			}
		})
	}
}

// A permissions error must win over the generic bisync abort that follows it,
// which is what made the reference implementation's failures opaque.
func TestPermissionsBeatsBisyncAbort(t *testing.T) {
	out := "ERROR : f: Failed to copy: Access is denied.\nERROR : Bisync aborted."
	if got := Classify(out).Kind; got != KindPermissions {
		t.Errorf("got %s, want %s", got, KindPermissions)
	}
}

// rclone prints "must run --resync" for a changed filter file too, but that
// needs a human decision where a lost baseline does not.
func TestFilterChangePausesBeforeResync(t *testing.T) {
	out := "ERROR : Bisync critical error: filters file has changed (must run --resync): f.txt\nERROR : Bisync aborted. Must run --resync to recover."
	f := Classify(out)
	if f.Kind != KindFilterChange || !f.Pause {
		t.Errorf("got %s (pause %v), want %s with pause", f.Kind, f.Pause, KindFilterChange)
	}
}

func TestMountFailures(t *testing.T) {
	cases := map[string]Kind{
		"CRITICAL: Fatal error: failed to mount FUSE fs: mount stopped before calling Init: mount failed: cgofuse: cannot find winfsp": KindNoMountDriver,
		"fusermount3: command not found":                              KindNoMountDriver,
		"failed to mount FUSE fs: mountpoint path already exists: X:": KindMountBusy,
	}
	for out, want := range cases {
		if got := Classify(out).Kind; got != want {
			t.Errorf("Classify(%q) = %s, want %s", out, got, want)
		}
	}
}
