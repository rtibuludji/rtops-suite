package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"retlinx/secops/ioc-sweep/internal/targets"
	"retlinx/secops/ioc-sweep/internal/targets/qradar"
	"retlinx/secops/ioc-sweep/internal/targets/trellix/hx"
	"syscall"
)

var (
	version   = "dev"
	commit    = "none"
	builddate = "unknown"
	author    = "rtibuludji"
)

const defaultDBPath = "ioc-sweep.db"

func printUsage() {
	fmt.Printf("\nioc-sweep %s - Client Side Advisory IoC Sweeper (%s-%s by %s)", version, builddate, commit, author)
	fmt.Println(`
Usage:
  ioc-sweep <command> [flags]

Commands:
  load      Parse an IoC file and queue items into db
  status    Show processing progress for an advisory

Examples:
  ioc-sweep load --adv "ADV-2026-1211" --file iocs.txt --type sha256
  ioc-sweep status --adv "ADV-2026-1211"
	`)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	targetRegistry, err := targets.NewRegistry(
		hx.New(),
		qradar.New(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to register the targets: %v", err)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "load":
		load(ctx, targetRegistry, os.Args[2:])
	case "sweep":
		sweep(ctx, targetRegistry, os.Args[2:])
	case "status":
		status(ctx, targetRegistry, os.Args[2:])
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}

}
