package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/WentTheFox/FoxCloud/internal/classify"
	"github.com/WentTheFox/FoxCloud/internal/config"
	"github.com/WentTheFox/FoxCloud/internal/state"
)

// TestMain lets the test binary act as a fake rclone for tests that need to
// control what the tool prints and whether it succeeds.
func TestMain(m *testing.M) {
	if dir := os.Getenv("FOXCLOUD_FAKE_RCLONE_DIR"); dir != "" {
		os.Exit(fakeRclone(dir))
	}
	os.Exit(m.Run())
}

func fakeRclone(dir string) int {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "lsf" {
		return 0 // the long-name warning scan
	}
	f, err := os.OpenFile(filepath.Join(dir, "calls.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 2
	}
	fmt.Fprintln(f, strings.Join(args, " "))
	f.Close()
	if !slices.Contains(args, "--resync") || os.Getenv("FOXCLOUD_FAKE_RCLONE_FAIL_RESYNC") != "" {
		fmt.Fprintln(os.Stderr, "ERROR : Bisync critical error: must run --resync")
		return 1
	}
	return 0
}

func fakeResyncEngine(t *testing.T, dir string) *Engine {
	t.Helper()
	t.Setenv("FOXCLOUD_FAKE_RCLONE_DIR", dir)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Jobs: []config.Job{{
		Name: "j", Role: config.RoleBisync, LocalPath: filepath.Join(dir, "local"), MaxDeletePercent: 5,
	}}}
	return &Engine{
		Cfg: cfg, Store: state.Store{Dir: filepath.Join(dir, "state")}, Rclone: exe, Out: io.Discard,
		envFn: func(context.Context) ([]string, error) { return nil, nil },
	}
}

func fakeBisyncCalls(t *testing.T, dir string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "calls.log"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if strings.HasPrefix(line, "bisync ") {
			out = append(out, line)
		}
	}
	return out
}

func TestBisyncRebuildsALostBaselineInTheSamePass(t *testing.T) {
	dir := t.TempDir()
	e := fakeResyncEngine(t, dir)
	if err := e.Store.Save("j", state.Job{Resynced: true}); err != nil {
		t.Fatal(err)
	}
	resyncs := 0
	err := e.Run(context.Background(), "j", RunOptions{OnResync: func() { resyncs++ }})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	calls := fakeBisyncCalls(t, dir)
	if len(calls) != 2 {
		t.Fatalf("bisync calls = %d (%q), want a normal pass then a resync", len(calls), calls)
	}
	if strings.Contains(calls[0], "--resync") {
		t.Errorf("first call already resynced: %s", calls[0])
	}
	if !strings.Contains(calls[1], "--resync") || !strings.Contains(calls[1], "--resync-mode newer") {
		t.Errorf("second call = %s, want --resync --resync-mode newer", calls[1])
	}
	if resyncs != 1 {
		t.Errorf("OnResync calls = %d, want 1", resyncs)
	}
	st, err := e.Store.Load("j")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Resynced || st.LastFailure != nil || st.LastSuccess.IsZero() {
		t.Errorf("state = %+v, want resynced, no failure and a last success", st)
	}
}

func TestBisyncDoesNotRetryResyncForever(t *testing.T) {
	dir := t.TempDir()
	e := fakeResyncEngine(t, dir)
	t.Setenv("FOXCLOUD_FAKE_RCLONE_FAIL_RESYNC", "1")
	if err := e.Store.Save("j", state.Job{Resynced: true}); err != nil {
		t.Fatal(err)
	}
	err := e.Run(context.Background(), "j", RunOptions{})
	var se *SyncError
	if !errors.As(err, &se) || se.Kind != classify.KindNeedsResync {
		t.Fatalf("Run error = %v, want a needs-resync SyncError", err)
	}
	if calls := fakeBisyncCalls(t, dir); len(calls) != 2 {
		t.Errorf("bisync calls = %d, want one normal pass and one resync attempt", len(calls))
	}
	st, err := e.Store.Load("j")
	if err != nil {
		t.Fatal(err)
	}
	if st.Resynced || st.LastFailure == nil || st.LastFailure.Kind != string(classify.KindNeedsResync) {
		t.Errorf("state = %+v, want resynced=false and the failure recorded", st)
	}
}

func TestRcloneIsLookedUpAgainWhenItsPathIsGone(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "rclone")
	dir := t.TempDir()
	name := "rclone"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	moved := filepath.Join(dir, name)
	if err := os.WriteFile(moved, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	e := &Engine{Rclone: gone}
	if got := e.rclone(); got != moved {
		t.Errorf("rclone() = %q, want %q", got, moved)
	}
}
