package main

import (
	"context"
	"fmt"
	"log"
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

const DefaultDBPath = "ioc-sweep.db"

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
		log.Fatal(err)
	}

	switch os.Args[1] {
	case "load":
		err := Load(ctx, targetRegistry, os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Load: %v\n", err)
		}
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	// started, err := targetReg.InitAll(ctx)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer func() {
	// 	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// 	defer cancel()
	// 	_ = targets.CloseAll(shutdownCtx, started)
	// }()

	// printUsage()

}
