package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
)

var (
	version = "dev"
	commit  = "none"
	build   = "unknown"

	build_id = commit + "-" + build
)

func main() {
	verbose := flag.Bool("v", false, "enable verbose debug output")
	credentialJson := flag.String("credential", "credentials.json", "path to credentials.json")
	showVersion := flag.Bool("version", false, "print version information")

	flag.Usage = func() {
		printBanner()
		fmt.Fprintf(os.Stderr, "Usage: %s [-v] <command> [flags]\n\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Commands:")
		fmt.Fprintln(os.Stderr, "  exec      Run a script on one or multiple remote targets")
		fmt.Fprintln(os.Stderr, "  version   Print version information")
		fmt.Fprintln(os.Stderr, "\nGlobal Flags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		printBanner()
		os.Exit(0)
	}

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(2)
	}

	initLogger(*verbose)

	cmd := flag.Arg(0)
	args := flag.Args()[1:]

	switch cmd {
	case "exec":
		runExec(*credentialJson, args)
	case "version":
		printBanner()
	default:
		exitUsageError(fmt.Sprintf("unknown command %q", cmd))
	}
}

func initLogger(verbose bool) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	opts := &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, opts)))
}

func printBanner() {
	fmt.Fprintf(os.Stdout, "rtremote-cmd - run command from remote\n")
	fmt.Fprintf(os.Stdout, "version: %s, build: %s\n\n", version, build_id)
}
