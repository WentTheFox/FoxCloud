package daemon

import "time"

// StartingRev is the Rev of a view while the daemon is on its way up.
const StartingRev = "starting"

// startingRecheck is how long a client waits on the socket while the service
// is starting before it asks the service manager again. The wait itself is
// event-driven (the socket appearing ends it); this single timer only keeps a
// service that died while starting from being shown as starting forever.
const startingRecheck = 2 * time.Minute

// serviceStarting reports whether the service manager is bringing the daemon
// up even though nothing is listening yet: the logon delay, the boot wait, or
// the moments between launching and listening. It is a variable so tests can
// pin it.
var serviceStarting = platformStarting

// StartingView is what a client sees while the daemon has been asked to start
// but is not listening yet.
func StartingView() View { return View{Rev: StartingRev, Starting: true, Jobs: []Event{}} }

// NotRunningView is the view when nothing is listening: starting, or offline
// for good.
func NotRunningView() View {
	if serviceStarting() {
		return StartingView()
	}
	return OfflineView()
}
