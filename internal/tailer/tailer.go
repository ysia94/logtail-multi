// Package tailer reads lines from files, optionally following their growth.
package tailer

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
	"time"
)

// Record is one line read from a file.
type Record struct {
	Source string
	Text   string
}

// Options controls how a Tailer reads files.
type Options struct {
	Follow    bool
	FromStart bool
	Poll      time.Duration
}

func (o Options) interval() time.Duration {
	if o.Poll <= 0 {
		return 250 * time.Millisecond
	}
	return o.Poll
}

// Tailer reads a fixed set of files.
type Tailer struct {
	paths []string
	opts  Options
}

// New returns a Tailer for paths.
func New(paths []string, opts Options) *Tailer {
	return &Tailer{paths: paths, opts: opts}
}

// Run reads every file once and keeps polling when Follow is set. Records are
// handed to emit as they arrive. Run returns when the context is cancelled or,
// without Follow, after the first pass over every file.
func (t *Tailer) Run(ctx context.Context, emit func(Record)) error {
	readers := make([]*reader, 0, len(t.paths))
	for _, path := range t.paths {
		r, err := open(path, t.opts)
		if err != nil {
			for _, done := range readers {
				done.close()
			}
			return err
		}
		readers = append(readers, r)
	}
	defer func() {
		for _, r := range readers {
			r.close()
		}
	}()

	for {
		progressed := false
		for _, r := range readers {
			n, err := r.pump(emit)
			if n > 0 {
				progressed = true
			}
			if err != nil {
				return err
			}
		}
		if !t.opts.Follow {
			for _, r := range readers {
				r.flush(emit)
			}
			return nil
		}
		if progressed {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(t.opts.interval()):
		}
	}
}

type reader struct {
	path    string
	file    *os.File
	buf     *bufio.Reader
	pending string
}

func open(path string, opts Options) (*reader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	if opts.Follow && !opts.FromStart {
		if _, err := file.Seek(0, io.SeekEnd); err != nil {
			file.Close()
			return nil, err
		}
	}
	return &reader{path: path, file: file, buf: bufio.NewReader(file)}, nil
}

func (r *reader) close() { r.file.Close() }

// pump emits every complete line currently available. A trailing fragment
// without a newline is held back until the rest of it shows up.
func (r *reader) pump(emit func(Record)) (int, error) {
	count := 0
	for {
		line, err := r.buf.ReadString('\n')
		if err != nil && err != io.EOF {
			return count, err
		}
		r.pending += line
		if err == io.EOF {
			return count, nil
		}
		emit(Record{Source: r.path, Text: strings.TrimRight(r.pending, "\r\n")})
		r.pending = ""
		count++
	}
}

// flush emits a leftover fragment once a non-followed file is finished.
func (r *reader) flush(emit func(Record)) {
	if r.pending == "" {
		return
	}
	emit(Record{Source: r.path, Text: strings.TrimRight(r.pending, "\r\n")})
	r.pending = ""
}
