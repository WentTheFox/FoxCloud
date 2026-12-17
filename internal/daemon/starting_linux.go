package daemon

import (
	"os/exec"
	"strings"
)

// platformStarting asks systemd. "activating" covers the boot wait in the
// unit's ExecStartPre lines; "active" without a socket is the moment between
// launching and listening. A unit waiting to restart after a crash
// (auto-restart) is failing, not starting.
func platformStarting() bool {
	out, err := exec.Command("systemctl", "--user", "show", "foxcloudd", "-p", "ActiveState", "-p", "SubState").Output()
	if err != nil {
		return false
	}
	var active, sub string
	for _, l := range strings.Split(string(out), "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch k {
		case "ActiveState":
			active = v
		case "SubState":
			sub = v
		}
	}
	if sub == "auto-restart" {
		return false
	}
	return active == "activating" || active == "active" || active == "reloading"
}
