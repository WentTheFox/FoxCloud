package rclone

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"sort"
	"sync"
)

// Dry runs name each deletion on its own line: sync as "name: Skipped delete
// as --dry-run is set", bisync as "Queue delete  - name".
var (
	skippedDelete = regexp.MustCompile(`(?:NOTICE|INFO|DEBUG)\s*:\s*(.+?): Skipped (?:delete|remove directory)\b`)
	queuedDelete  = regexp.MustCompile(`Queue delete\s+-\s+(.+?)\s*$`)
)

// DeleteLister collects, from the output of a dry run, every file the real run
// would delete. Unlike the captured tail of the output it keeps them all, so a
// person reviewing a "too many deletes" pause sees the whole list.
type DeleteLister struct {
	mu    sync.Mutex
	buf   []byte
	seen  map[string]bool
	paths []string
}

// Write implements io.Writer; lines may arrive in pieces of any size.
func (d *DeleteLister) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.buf = append(d.buf, p...)
	for {
		i := bytes.IndexByte(d.buf, '\n')
		if i < 0 {
			break
		}
		d.line(string(bytes.TrimRight(d.buf[:i], "\r")))
		d.buf = d.buf[i+1:]
	}
	return len(p), nil
}

func (d *DeleteLister) line(l string) {
	m := skippedDelete.FindStringSubmatch(l)
	if m == nil {
		m = queuedDelete.FindStringSubmatch(l)
	}
	if m == nil || d.seen[m[1]] {
		return
	}
	if d.seen == nil {
		d.seen = map[string]bool{}
	}
	d.seen[m[1]] = true
	d.paths = append(d.paths, m[1])
}

// Paths returns the collected paths, sorted.
func (d *DeleteLister) Paths() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.buf) > 0 {
		d.line(string(bytes.TrimRight(d.buf, "\r")))
		d.buf = nil
	}
	out := append([]string(nil), d.paths...)
	sort.Strings(out)
	return out
}

// Report writes the list of deletions and how to go ahead with them.
func (d *DeleteLister) Report(w io.Writer) {
	paths := d.Paths()
	if len(paths) == 0 {
		fmt.Fprintln(w, "\nThis pass would not delete anything.")
		return
	}
	fmt.Fprintf(w, "\n%d file(s) or folder(s) would be deleted:\n", len(paths))
	for _, p := range paths {
		fmt.Fprintln(w, "  - "+p)
	}
	fmt.Fprintln(w, "\nIf that is what you want, run the same command with -force instead of -dry-run.")
}
