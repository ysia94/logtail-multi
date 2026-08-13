// Package merge orders log lines from several files by their timestamp prefix.
package merge

import (
	"sort"
	"strings"
	"time"
)

// Line is one log record tagged with the file it came from.
type Line struct {
	Time   time.Time
	Source string
	Text   string
}

// layouts are tried in order against the leading token of a line.
var layouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
	"15:04:05",
}

// ParseTimestamp reads the first whitespace-delimited token of line and parses
// it with the layouts this package understands.
func ParseTimestamp(line string) (time.Time, bool) {
	token, _, _ := strings.Cut(strings.TrimSpace(line), " ")
	if token == "" {
		return time.Time{}, false
	}
	for _, layout := range layouts {
		if ts, err := time.Parse(layout, token); err == nil {
			return ts, true
		}
	}
	return time.Time{}, false
}

// Merger collects lines and releases them ordered by timestamp.
type Merger struct {
	buf []Line
}

// New returns an empty Merger.
func New() *Merger { return &Merger{} }

// Add appends lines to the pending buffer.
func (m *Merger) Add(lines ...Line) {
	m.buf = append(m.buf, lines...)
}

// Pending reports how many lines are buffered.
func (m *Merger) Pending() int { return len(m.buf) }

// Drain returns the buffered lines in timestamp order and clears the buffer.
// Lines with equal timestamps are ordered by source path.
func (m *Merger) Drain() []Line {
	out := m.buf
	m.buf = nil
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Time.Equal(out[j].Time) {
			return out[i].Source < out[j].Source
		}
		return out[i].Time.Before(out[j].Time)
	})
	return out
}
