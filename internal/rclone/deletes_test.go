package rclone

import (
	"reflect"
	"strings"
	"testing"
)

func TestDeleteListerCollectsSyncAndBisyncLines(t *testing.T) {
	var d DeleteLister
	in := "2026/11/23 10:00:00 NOTICE: docs/b.txt: Skipped delete as --dry-run is set (size 4)\r\n" +
		"2026/11/23 10:00:00 INFO  : docs/a.txt: Skipped delete as --dry-run is set (size 1)\n" +
		"2026/11/23 10:00:00 NOTICE: docs/a.txt: Skipped delete as --dry-run is set (size 1)\n" +
		"2026/11/23 10:00:00 NOTICE: old: Skipped remove directory as --dry-run is set\n" +
		"2026/11/23 10:00:00 INFO  : - Path2    Queue delete                                   - c/d.txt\n" +
		"2026/11/23 10:00:00 INFO  : docs/new.txt: Skipped copy as --dry-run is set\n"
	// A line may be split across writes.
	for i := 0; i < len(in); i += 7 {
		d.Write([]byte(in[i:min(i+7, len(in))]))
	}
	want := []string{"c/d.txt", "docs/a.txt", "docs/b.txt", "old"}
	if got := d.Paths(); !reflect.DeepEqual(got, want) {
		t.Errorf("paths = %q, want %q", got, want)
	}
	var out strings.Builder
	d.Report(&out)
	if !strings.Contains(out.String(), "4 file(s)") || !strings.Contains(out.String(), "-force") {
		t.Errorf("report = %q", out.String())
	}
}
