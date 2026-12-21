// Package engine runs one sync pass for a job and records the outcome.
package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"time"

	"github.com/WentTheFox/FoxCloud/internal/classify"
	"github.com/WentTheFox/FoxCloud/internal/config"
	"github.com/WentTheFox/FoxCloud/internal/rclone"
	"github.com/WentTheFox/FoxCloud/internal/secret"
	"github.com/WentTheFox/FoxCloud/internal/state"
)

// ErrPaused means the job is waiting for a human to resume it.
var ErrPaused = errors.New("job is paused")

// PausedError is ErrPaused with the kind of failure that caused the pause, so a
// client can offer the right way out.
type PausedError struct {
	Kind string
	Msg  string
}

func (e *PausedError) Error() string        { return e.Msg }
func (e *PausedError) Is(target error) bool { return target == ErrPaused }

func paused(p *state.Failure, format string, args ...any) error {
	return &PausedError{Kind: p.Kind, Msg: fmt.Sprintf(format, args...)}
}

// SyncError is a classified failure of a sync pass.
type SyncError struct{ classify.Failure }

func (e *SyncError) Error() string { return e.Message }

type Engine struct {
	// envFn replaces the real remote definition; tests point the remote at a
	// local folder with it.
	envFn  func(ctx context.Context) ([]string, error)
	Cfg    *config.Config
	Store  state.Store
	Rclone string
	Out    io.Writer
	Now    func() time.Time
}

type RunOptions struct {
	DryRun bool
	Force  bool
	// OnPlan, for a dry run, receives the files the pass would delete instead
	// of them being printed.
	OnPlan func(deletes []string)
	// OnResync is called when the pass is a full bisync resync, which has no
	// meaningful progress estimate.
	OnResync func()
	// OnDirection is called as a bisync pass switches between uploading and
	// downloading, following rclone's own log rather than polling it.
	OnDirection func(rclone.Direction)
	// OnFile is called for each file or folder the pass changes, following
	// rclone's own log. It feeds the change history.
	OnFile func(rclone.FileEvent)
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

// Run performs one sync pass for the named job.
func (e *Engine) Run(ctx context.Context, name string, opts RunOptions) error {
	job, ok := e.Cfg.Job(name)
	if !ok {
		return fmt.Errorf("no job named %q", name)
	}
	if job.Role == config.RoleMount {
		return fmt.Errorf("job %q is a mount job; mounting is not implemented yet", name)
	}
	st, err := e.Store.Load(name)
	if err != nil {
		return err
	}
	// A dry run changes nothing and a forced run is the way out of a pause, so
	// both may go ahead; a plain run waits for a human.
	if st.Paused != nil && !opts.DryRun && !opts.Force {
		return paused(st.Paused, "%v: %s (run `foxcloud resume %s` once fixed)", ErrPaused, st.Paused.Message, name)
	}
	if job.RequireMount != "" {
		if err := checkMounted(job.RequireMount); err != nil {
			return fmt.Errorf("required mount unavailable: %w", err)
		}
	}
	if err := os.MkdirAll(job.LocalPath, 0o755); err != nil {
		return err
	}

	// A mirror copies ciphertext, so it neither needs the crypt key nor has
	// plain names to check.
	mirror := job.Role == config.RoleMirror
	env, err := e.remoteEnv(ctx, !mirror)
	if err != nil {
		return err
	}
	// resync is set when bisync has no usable baseline: its first run, or
	// after a resume that asked for a new one. A bisync pass that loses its
	// baseline later gets one immediate --resync retry below.
	resync := job.Role == config.RoleBisync && !st.Resynced
	firstRun := resync

	if !mirror {
		e.warnLongNames(ctx, job)
	}

	st.LastAttempt = e.now()
	var onRec func(rclone.LogRecord)
	var tracker *rclone.FileTracker
	roleWay := rclone.Upload // push; a pull downloads
	if job.Role == config.RolePull || mirror {
		roleWay = rclone.Download
	}
	// A mirror's file names are ciphertext, which means nothing in the history.
	if opts.OnFile != nil && !opts.DryRun && !mirror {
		tracker = rclone.NewFileTracker(roleWay) // bisync is corrected by its own announcements
	}
	if !opts.DryRun && (tracker != nil || opts.OnDirection != nil) {
		// A push or pull has one direction, known from the start; what it does
		// not know is when it stops scanning and starts moving data. The first
		// stats block showing a transfer, or the first finished file, says so.
		started := job.Role == config.RoleBisync
		work := func() {
			if !started && opts.OnDirection != nil {
				started = true
				opts.OnDirection(roleWay)
			}
		}
		onRec = func(r rclone.LogRecord) {
			if opts.OnDirection != nil && job.Role == config.RoleBisync {
				if d, ok := rclone.BisyncDirection(r.Msg); ok {
					opts.OnDirection(d)
				}
			}
			if r.Working {
				work()
			}
			if tracker != nil {
				if ev, ok := tracker.Feed(r); ok {
					work()
					opts.OnFile(ev)
				}
			}
		}
	}
	out := e.Out
	var planned *rclone.DeleteLister
	if opts.DryRun {
		planned = &rclone.DeleteLister{}
		out = io.MultiWriter(e.Out, planned)
	}
	attemptedResync := resync
	for {
		if resync {
			if firstRun {
				fmt.Fprintln(e.Out, "first bisync run: establishing baseline with --resync (newer wins)")
			} else {
				fmt.Fprintln(e.Out, "bisync lost its previous state: rebuilding its baseline with --resync (newer wins)")
			}
			if opts.OnResync != nil {
				opts.OnResync()
			}
		}
		args, err := rclone.Args(job, rclone.Options{
			DryRun: opts.DryRun, Force: opts.Force, Resync: resync, Now: e.now(),
			JSONLog: !opts.DryRun && (opts.OnDirection != nil || opts.OnFile != nil),
		})
		if err != nil {
			return err
		}
		output, runErr := rclone.RunLog(ctx, e.rclone(), args, env, out, onRec)
		if opts.DryRun {
			if runErr == nil {
				if opts.OnPlan != nil {
					opts.OnPlan(planned.Paths())
				} else {
					planned.Report(e.Out)
				}
			}
			return runErr // a dry run must not change the recorded state
		}
		if runErr == nil {
			st.LastSuccess, st.LastFailure, st.Paused = e.now(), nil, nil
			st.Resynced = st.Resynced || job.Role == config.RoleBisync
			return e.Store.Save(name, st)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		f := classify.Classify(output)
		if f.Kind == classify.KindNeedsResync && job.Role == config.RoleBisync && !attemptedResync {
			// Bisync lost its listings: rebuild the baseline with --resync
			// straight away instead of failing every later pass the same way.
			st.Resynced = false
			if err := e.Store.Save(name, st); err != nil {
				return errors.Join(&SyncError{f}, err)
			}
			resync, firstRun, attemptedResync = true, false, true
			continue
		}
		rec := &state.Failure{Kind: string(f.Kind), Message: f.Message, At: e.now()}
		st.LastFailure = rec
		if f.Pause {
			st.Paused = rec
		}
		if err := e.Store.Save(name, st); err != nil {
			return errors.Join(&SyncError{f}, err)
		}
		return &SyncError{f}
	}
}

// rclone returns the path to run. A long-lived daemon can outlast it: a
// package upgrade may move the program to a new versioned folder, so a path
// that has gone is looked up in PATH again.
func (e *Engine) rclone() string {
	if _, err := os.Stat(e.Rclone); errors.Is(err, fs.ErrNotExist) {
		if bin, err := exec.LookPath("rclone"); err == nil {
			return bin
		}
	}
	return e.Rclone
}

// Usage reports how full the remote storage is.
func (e *Engine) Usage(ctx context.Context) (rclone.Usage, error) {
	env, err := e.remoteEnv(ctx, true)
	if err != nil {
		return rclone.Usage{}, err
	}
	return rclone.About(ctx, e.rclone(), env)
}

// Resume clears a job's pause so syncing can continue.
func (e *Engine) Resume(name string) error {
	st, err := e.Store.Load(name)
	if err != nil {
		return err
	}
	if st.Paused != nil && st.Paused.Kind == string(classify.KindFilterChange) {
		st.Resynced = false // the next run rebuilds the baseline
	}
	st.Paused = nil
	return e.Store.Save(name, st)
}

// remoteEnv defines the rclone remotes. withCrypt is false for a mirror job,
// which reads the raw remote and so never touches the master key.
func (e *Engine) remoteEnv(ctx context.Context, withCrypt bool) ([]string, error) {
	if e.envFn != nil {
		return e.envFn(ctx)
	}
	if !withCrypt {
		remote, err := e.resolveRemote(ctx)
		if err != nil {
			return nil, err
		}
		cfg := *e.Cfg
		cfg.Remote = remote
		return rclone.Env(&cfg, "", ""), nil
	}
	key, err := secret.Resolve(ctx, e.Cfg.Crypt.KeyCommand)
	if err != nil {
		return nil, err
	}
	if key == "" {
		return nil, errors.New("crypt.key_command is not set; refusing to sync unencrypted")
	}
	pw, salt, err := secret.Derive(key)
	if err != nil {
		return nil, err
	}
	obsPw, obsSalt := rclone.Obscure(pw), rclone.Obscure(salt)
	remote, err := e.resolveRemote(ctx)
	if err != nil {
		return nil, err
	}
	cfg := *e.Cfg
	cfg.Remote = remote
	return rclone.Env(&cfg, obsPw, obsSalt), nil
}
