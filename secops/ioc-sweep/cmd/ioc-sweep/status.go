package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"text/tabwriter"

	"retlinx/secops/ioc-sweep/internal/store"
	"retlinx/secops/ioc-sweep/internal/targets"
)

func status(ctx context.Context, targetRegistry *targets.Registry, args []string) error {

	fs := flag.NewFlagSet("load", flag.ExitOnError)

	// advID := fs.String("adv", "", "Advisory ID or reference name (required)")
	dbPath := fs.String("db", defaultDBPath, "Path to SQLite database file")

	fs.Parse(args)

	db, err := store.Open(ctx, *dbPath, targetRegistry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open SQLite DB: %v\n", err)
		os.Exit(2)
	}
	defer db.Close()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ADV ID\tTOTAL\tQRADAR PENDING\tTRELLIX PENDING")
	fmt.Fprintln(w, "----\t-----\t--------------\t---------------")

	return nil
}
