// Package main provides the entry point for vcsstat CLI.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/cyenx/vcsstat/internal/cli"
	"github.com/cyenx/vcsstat/internal/core"
	"github.com/cyenx/vcsstat/internal/model"
	"github.com/cyenx/vcsstat/internal/output"
	"github.com/cyenx/vcsstat/internal/timerange"
	"github.com/cyenx/vcsstat/internal/vcs"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse CLI options
	opts, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, cli.Usage())
		return err
	}

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Fprintln(os.Stderr, "\nInterrupted, cancelling...")
		cancel()
	}()

	// Create dependencies
	runner := vcs.NewDefaultRunner()
	timeParser := timerange.NewParser(nil)
	service := core.NewService(runner, timeParser, opts.RepoConcurrency, opts.DiffConcurrency)
	formatter := output.NewFormatter()

	// Build input
	input := model.BatchInput{
		Repos:           opts.Repos,
		Author:          opts.Author,
		TimeRangeRaw:    opts.TimeRange,
		DirectOnly:      true,
		RepoConcurrency: opts.RepoConcurrency,
		DiffConcurrency: opts.DiffConcurrency,
	}

	// Run statistics collection
	result, err := service.Run(ctx, input)
	if err != nil {
		return err
	}

	// Check if all repositories failed
	if result.Failed == len(result.RepoResults) {
		return fmt.Errorf("all repositories failed")
	}

	// Output results
	fmt.Print(formatter.FormatBatchResult(result))

	return nil
}
