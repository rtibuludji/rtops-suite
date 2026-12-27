package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"retlinx/secops/ioc-sweep/internal/parser"
	"retlinx/secops/ioc-sweep/internal/store"
	"retlinx/secops/ioc-sweep/internal/targets"
)

func load(ctx context.Context, targetRegistry *targets.Registry, args []string) error {
	fs := flag.NewFlagSet("load", flag.ExitOnError)

	advID := fs.String("adv", "", "Advisory ID or reference name (required)")
	filePath := fs.String("file", "", "Path to raw IoC text file (required)")
	iocTypeStr := fs.String("type", "auto", "IOC type in file")
	dbPath := fs.String("db", defaultDBPath, "Path to SQLite database file")

	fs.Parse(args)

	if *advID == "" || *filePath == "" {
		fmt.Fprintln(os.Stderr, "Error: both --adv and --file and --type are required")
		fs.Usage()
		os.Exit(2)
	}

	iocType, err := parser.ParseTypeFlag(*iocTypeStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	f, err := os.Open(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open IoC file: %v\n", err)
		os.Exit(2)
	}
	defer f.Close()

	res, err := parser.ParseReader(f, iocType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse IoCs: %v\n", err)
		os.Exit(2)
	}

	// Alert immediately if any lines failed validation or mismatched --type
	if len(res.Skipped) > 0 {
		fmt.Fprintf(os.Stderr, "Warning: %d line(s) skipped:\n", len(res.Skipped))
		for _, msg := range res.Skipped {
			fmt.Fprintf(os.Stderr, "  - %s\n", msg)
		}
		fmt.Fprintln(os.Stderr)
	}

	db, err := store.Open(ctx, *dbPath, targetRegistry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open SQLite DB: %v\n", err)
		os.Exit(2)
	}
	defer db.Close()

	inserted, err := db.InsertIOCs(ctx, targetRegistry, *advID, res.Items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to insert IoCs: %v\n", err)
		os.Exit(2)
	}

	fmt.Printf("[%s] Loaded %d valid %s IoCs (%d newly added, %d already existed)\n\n",
		*advID, len(res.Items), iocType, inserted, len(res.Items)-inserted)

	return nil

}
