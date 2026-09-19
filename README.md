# logtail-multi

Tail several log files and print their lines as one stream ordered by the
timestamp prefix at the start of each line.

## Quick start

```
go build -o logtail .
./logtail /var/log/app.log /var/log/worker.log --follow
```

Output looks like this:

```
2024-05-11T09:12:03Z /var/log/app.log: 2024-05-11T09:12:03Z listening on :8080
2024-05-11T09:12:04Z /var/log/worker.log: 2024-05-11T09:12:04Z job 41 finished
2024-05-11T09:12:07Z /var/log/app.log: 2024-05-11T09:12:07Z shutdown requested
```

## How it works

- every path is opened once; with --follow the reader seeks to the end first
- complete lines are buffered and sorted by parsed timestamp, ties break on path
- the buffer flushes every 256 records and once more when the run ends
- timestamps without a zone are read as UTC

## Flags

| flag | default | meaning |
| --- | --- | --- |
| --follow | false | keep polling the files for new lines |
| --from-start | false | read existing content instead of seeking to the end |
| --poll | 250ms | wait between polls while following |

## Output format

`<timestamp> <path>: <line>` on stdout, one record per line. A line with no
parseable prefix gets the current time so it still reaches the stream.

## Project layout

```
main.go                      flag parsing and output
internal/merge/merge.go      timestamp parsing and ordering
internal/tailer/tailer.go    file readers and follow loop
internal/merge/merge_test.go
internal/tailer/tailer_test.go
```

## Development

```
go vet ./...
go test ./...
```

## Limits

Rotation is not detected: a truncated or replaced file keeps the old handle
until the process restarts. Polling keeps the tool portable but adds latency
between a write and its appearance.
