package tailer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestRunReadsWholeFiles(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.log", "2024-05-11T09:00:01Z one\n2024-05-11T09:00:03Z two\n")
	b := writeFile(t, dir, "b.log", "2024-05-11T09:00:02Z three\n")

	var got []Record
	tail := New([]string{a, b}, Options{FromStart: true})
	if err := tail.Run(context.Background(), func(r Record) { got = append(got, r) }); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("read %d records, want 3", len(got))
	}
	if got[0].Source != a || got[2].Source != b {
		t.Fatalf("unexpected sources: %+v", got)
	}
}

func TestRunFlushesTrailingFragment(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "tail.log", "2024-05-11T09:00:01Z no newline")
	var got []Record
	tail := New([]string{path}, Options{FromStart: true})
	if err := tail.Run(context.Background(), func(r Record) { got = append(got, r) }); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(got) != 1 || got[0].Text != "2024-05-11T09:00:01Z no newline" {
		t.Fatalf("unexpected records: %+v", got)
	}
}

func TestRunFollowStopsOnCancel(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "empty.log", "")
	ctx, cancel := context.WithCancel(context.Background())
	tail := New([]string{path}, Options{Follow: true, FromStart: true, Poll: time.Millisecond})
	done := make(chan error, 1)
	go func() { done <- tail.Run(ctx, func(Record) {}) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("tailer did not stop")
	}
}
