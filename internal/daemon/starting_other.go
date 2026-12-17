//go:build !windows && !linux

package daemon

func platformStarting() bool { return false }
