// Package daemon runs FoxCloud's sync jobs on their own and tells interested
// clients (the tray, the Plasma widget, the CLI) what each job is doing.
package daemon

import (
	"path/filepath"
	"time"

	"github.com/WentTheFox/FoxCloud/internal/state"
)

// State is what a job is doing right now. It maps one to one onto the status
// icons. "Daemon not running" is deliberately not a State: only a client can
// know that, because the daemon is the thing that is missing.
type State string

const (
	StateWaiting     State = "waiting" // holding off after start-up; shown with the idle icon
	StateIdle        State = "idle"
	StateChecking    State = "checking" // a pass is comparing both sides; nothing is moving yet
	StateUploading   State = "uploading"
	StateDownloading State = "downloading"
	StateSyncing     State = "syncing" // both directions
	StateSynced      State = "synced"
	StateFailed      State = "failed"
	StatePaused      State = "paused"
	StateMounted     State = "mounted" // a mount job's drive is up; shown with the synced icon
)

// Event is the current state of one job (or, with an empty Job, a notice from
// the daemon itself). The daemon sends one whenever a
// job's state changes, so clients never have to poll.
type Event struct {
	Job string `json:"job"`
	// Role is the job's role (push, pull, bisync, mount), filled in by the daemon.
	Role    string `json:"role,omitempty"`
	State   State  `json:"state"`
	Message string `json:"message,omitempty"`
	// Kind, on a failed or paused job, is its classified failure (a
	// classify.Kind such as "too-many-deletes" or "name-too-long"), so a
	// client can offer the matching way out.
	Kind string    `json:"kind,omitempty"`
	At   time.Time `json:"at"`
	// Until is when a "waiting" hold ends.
	Until *time.Time `json:"until,omitempty"`
	// Update, on the one event whose Job is empty, is the newest release tag
	// the daemon has found. That event describes the daemon, not a job.
	Update string `json:"update,omitempty"`
	// Resync marks a full bisync resync: there is no progress estimate for one.
	Resync bool `json:"resync,omitempty"`
	// Conflicts is how many files in the job's folder have bisync conflict
	// copies waiting for a person to choose (see `foxcloud conflicts`).
	Conflicts int `json:"conflicts,omitempty"`
}

// Request is one line of JSON from a client.
type Request struct {
	Cmd string `json:"cmd"` // status, sync-now, stop, resume, subscribe
	Job string `json:"job,omitempty"`
}

// Response answers a Request. For "subscribe" it is followed by a stream of
// Event lines.
type Response struct {
	OK     bool    `json:"ok"`
	Error  string  `json:"error,omitempty"`
	Events []Event `json:"events,omitempty"`
}

// SocketPath is where the daemon listens.
func SocketPath() (string, error) {
	dir, err := state.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "foxcloud.sock"), nil
}
