// Command awesome validates the directory's entries, generates README.md and
// directory.json from them, and reports entries that need a second look.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/arxdsilva/awesome-ai/internal/cli"
)

func main() {
	os.Exit(run())
}

// run is main without os.Exit, so the deferred stop runs.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return cli.Run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
}
