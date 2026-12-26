package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"retlinx/ops/rtremote-cmd/internal/client"
	"retlinx/ops/rtremote-cmd/internal/output"
	"strconv"
	"strings"
	"sync"
	"time"
)

func runExec(args []string) {
	fs := flag.NewFlagSet("exec", flag.ExitOnError)

	// Target flags
	commonFlags := RegisterCommonFlags(fs)

	scriptFile := fs.String("script", "", "path to script file to execute")
	outputFile := fs.String("output", "output.csv", "path to CSV file for execution results")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [-v] exec [flags]\n\nFlags:\n", os.Args[0])
		fs.PrintDefaults()
	}

	_ = fs.Parse(args)

	runtimeContext, err := commonFlags.ValidateAndInit()
	if err != nil {
		exitUsageError(fmt.Sprintf("%v", err))
	}

	if *scriptFile == "" {
		exitUsageError("-script is required")
	}

	if *outputFile == "" {
		exitUsageError("-output cannot be empty")
	}

	// load scripts to file
	b, err := os.ReadFile(*scriptFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to read %s: %v\n", *scriptFile, err)
		os.Exit(2)
	}
	script := bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))

	var caCert []byte = nil
	if runtimeContext.Creds.WinRemote.CACert != "" {
		caCert, err = os.ReadFile(runtimeContext.Creds.WinRemote.CACert)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to read ca cert %s: %v\n", runtimeContext.Creds.WinRemote.CACert, err)
			os.Exit(2)
		}
	}

	csvOut, err := output.NewSafeCSVWriter(*outputFile)
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer csvOut.Close()

	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup

	for _, t := range runtimeContext.Targets {
		wg.Add(1)
		go func(target Target) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()

			var runner client.ScriptRunner
			var connErr error

			switch target.Protocol {
			case "ssh":
				runner, connErr = client.NewSSHScriptRunner(target.Host,
					runtimeContext.Creds.SSH.Port,
					runtimeContext.Creds.SSH.Username,
					runtimeContext.Creds.SSH.Password,
					runtimeContext.Creds.SSH.PrivateKey,
					runtimeContext.Creds.SSH.Passphrase)
			case "winrm":

				runner, connErr = client.NewWinRMScriptRunner(target.Host,
					runtimeContext.Creds.WinRemote.Port,
					runtimeContext.Creds.WinRemote.Tls,
					runtimeContext.Creds.WinRemote.Insecure,
					caCert,
					runtimeContext.Creds.WinRemote.Username,
					runtimeContext.Creds.WinRemote.Password)
			default:
				_ = csvOut.WriteRow([]string{target.Host, target.Protocol, "-1", "", "unsupported Protocol"})
				return
			}

			if connErr != nil {
				_ = csvOut.WriteRow([]string{target.Host, target.Protocol, "-1", "", connErr.Error()})
				return
			}
			defer runner.Close()

			stdout, stderr, exitCode, runErr := runner.RunScript(ctx, script)
			if runErr != nil && stderr == "" {
				stderr = runErr.Error()
			}

			// Strip trailing newlines so clean single-line outputs stay flat
			stdout = strings.TrimSpace(stdout)
			stderr = strings.TrimSpace(stderr)

			_ = csvOut.WriteRow([]string{
				target.Host,
				target.Protocol,
				strconv.Itoa(exitCode),
				stdout,
				stderr,
			})
		}(t)
	}

	wg.Wait()
	fmt.Printf("Done. Results written to %s\n", *outputFile)
}
