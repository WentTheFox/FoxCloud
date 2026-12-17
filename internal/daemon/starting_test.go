package daemon

import "testing"

// No test should depend on whether this machine's own service is starting.
func init() { serviceStarting = func() bool { return false } }

func TestNotRunningViewTellsStartingFromDead(t *testing.T) {
	defer func(f func() bool) { serviceStarting = f }(serviceStarting)
	serviceStarting = func() bool { return true }
	if v := NotRunningView(); v.Running || !v.Starting || v.Rev != StartingRev {
		t.Errorf("starting view = %+v", v)
	}
	serviceStarting = func() bool { return false }
	if v := NotRunningView(); v.Running || v.Starting || v.Rev != OfflineRev {
		t.Errorf("offline view = %+v", v)
	}
}
