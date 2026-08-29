package merge

import (
	"testing"
	"time"
)

func TestParseTimestamp(t *testing.T) {
	cases := []struct {
		line string
		ok   bool
	}{
		{"2024-05-11T09:12:03Z boot ok", true},
		{"2024-05-11T09:12:03.250Z tick", true},
		{"09:12:03 job done", true},
		{"no timestamp here", false},
		{"", false},
	}
	for _, tc := range cases {
		_, ok := ParseTimestamp(tc.line)
		if ok != tc.ok {
			t.Fatalf("ParseTimestamp(%q) ok = %v, want %v", tc.line, ok, tc.ok)
		}
	}
}

func TestDrainOrdersByTime(t *testing.T) {
	m := New()
	base := time.Date(2024, 5, 11, 9, 0, 0, 0, time.UTC)
	m.Add(
		Line{Time: base.Add(3 * time.Second), Source: "b.log", Text: "third"},
		Line{Time: base.Add(1 * time.Second), Source: "a.log", Text: "first"},
		Line{Time: base.Add(2 * time.Second), Source: "c.log", Text: "second"},
	)
	got := m.Drain()
	if len(got) != 3 {
		t.Fatalf("drained %d lines, want 3", len(got))
	}
	want := []string{"first", "second", "third"}
	for i, line := range got {
		if line.Text != want[i] {
			t.Fatalf("position %d = %q, want %q", i, line.Text, want[i])
		}
	}
	if m.Pending() != 0 {
		t.Fatalf("pending after drain = %d, want 0", m.Pending())
	}
}
