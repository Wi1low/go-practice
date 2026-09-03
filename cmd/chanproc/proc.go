package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Wi1low/go-practice/chanproc"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	file, err := os.Open(filepath.Join(".", "log", "app.log"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot open file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	lines := chanproc.Reader(ctx, file)
	entries := chanproc.Parser(ctx, lines)

	// Fan-out: 3 filter goroutines.
	nFilters := 3
	filters := make([]<-chan chanproc.LogEntry, nFilters)
	for i := 0; i < nFilters; i++ {
		filters[i] = chanproc.Filter(ctx, entries, "WARNING")
	}
	merged := chanproc.Merge(ctx, filters...)

	stats := chanproc.Aggregator(ctx, merged)
	chanproc.Sink(os.Stdout, stats)
}
