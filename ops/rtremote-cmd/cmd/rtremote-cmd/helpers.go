package main

import (
	"fmt"
	"os"
)

func exitUsageError(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\nRun '%s -h' for usage.\n", msg, os.Args[0])
	os.Exit(2) // Standard exit code for CLI flag/usage errors
}
