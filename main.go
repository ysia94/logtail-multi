// Command logtail merges lines from several log files by timestamp prefix.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ysia94/logtail-multi/internal/merge"
	"github.com/ysia94/logtail-multi/internal/tailer"
)

const flushThreshold = 256

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "logtail:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("logtail", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	follow := fs.Bool("follow", false, "keep reading as the files grow")
	fromStart := fs.Bool("from-start", false, "read existing content instead of seeking to the end")
	poll := fs.Duration("poll", 250*time.Millisecond, "poll interval used with --follow")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: logtail [flags] file [file...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	paths := fs.Args()
	if len(paths) == 0 {
		fs.Usage()
		return errors.New("no files given")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	merger := merge.New()
	flush := func() {
		for _, line := range merger.Drain() {
			fmt.Fprintf(out, "%s %s: %s\n", line.Time.Format(time.RFC3339), line.Source, line.Text)
		}
	}

	tail := tailer.New(paths, tailer.Options{Follow: *follow, FromStart: *fromStart, Poll: *poll})
	err := tail.Run(ctx, func(rec tailer.Record) {
		ts, ok := merge.ParseTimestamp(rec.Text)
		if !ok {
			ts = time.Now()
		}
		merger.Add(merge.Line{Time: ts, Source: rec.Source, Text: rec.Text})
		if merger.Pending() >= flushThreshold {
			flush()
		}
	})
	flush()
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
