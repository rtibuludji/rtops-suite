package main

import "fmt"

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
	printUsage()
}
