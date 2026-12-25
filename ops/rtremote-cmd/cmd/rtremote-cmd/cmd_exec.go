package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"retlinx/ops/rtremote-cmd/internal/client"
	"retlinx/ops/rtremote-cmd/internal/config"
	"retlinx/ops/rtremote-cmd/internal/output"
	"strconv"
	"strings"
	"sync"
)

func runExec(credentialsPath string, args []string) {
	fs := flag.NewFlagSet("exec", flag.ExitOnError)

	// Target flags
	target := fs.String("target", "", "single target IP or hostname")
	useSSH := fs.Bool("ssh", false, "connect via SSH (required with -target)")
	useWINRM := fs.Bool("winrm", false, "connect via WinRM (required with -target)")

	targetFile := fs.String("targets", "", "CSV file of targets (ip,protocol)")

	scriptFile := fs.String("script", "", "path to script file to execute")
	outputFile := fs.String("output", "output.csv", "path to CSV file for execution results")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [-v] exec [flags]\n\nFlags:\n", os.Args[0])
		fs.PrintDefaults()
	}

	_ = fs.Parse(args)

	if (*target == "") == (*targetFile == "") {
		exitUsageError("specify either -target or -targets (cannot use both)")
	}

	if *targetFile != "" && (*useSSH || *useWINRM) {
		exitUsageError("-ssh and -winrm cannot be used with -targets (protocol is read from the CSV)")
	}

	if *target != "" {
		if *useSSH == *useWINRM {
			exitUsageError("specify either -ssh or -winrm when using -target")
		}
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

	// load server
	var ssh = *useSSH
	var winrm = *useWINRM
	var targetServer []Target
	if *targetFile != "" {
		targetServer, ssh, winrm, err = loadServers(*targetFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to load host from %s: %v\n", *targetFile, err)
			os.Exit(2)
		}
	} else {
		if ssh {
			targetServer = append(targetServer, Target{Host: strings.TrimSpace(*target), Protocol: "ssh"})
		} else if winrm {
			targetServer = append(targetServer, Target{Host: strings.TrimSpace(*target), Protocol: "winrm"})
		} else {
			fmt.Fprintf(os.Stderr, "Error: unknown protocol\n")
			os.Exit(2)
		}
	}

	credentials, err := config.ResolveCredentials(credentialsPath, ssh, winrm)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to get credentials %v\n", err)
		os.Exit(2)
	}

	csvOut, err := output.NewSafeCSVWriter(*outputFile)
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer csvOut.Close()

	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup

	for _, t := range targetServer {
		wg.Add(1)
		go func(target Target) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			ctx, cancel := context.WithTimeout(context.Background(), 15)
			defer cancel()

			var runner client.ScriptRunner
			var connErr error

			switch target.Protocol {
			case "ssh":
				runner, connErr = client.NewSSHScriptRunner(target.Host,
					credentials.SSH.Port,
					credentials.SSH.Username,
					credentials.SSH.Password,
					credentials.SSH.PrivateKey)
			case "winrm":
				runner, connErr = client.NewWinRMScriptRunner(target.Host,
					credentials.WinRemote.Port,
					credentials.WinRemote.Tls,
					credentials.WinRemote.Insecure,
					nil,
					credentials.WinRemote.Username,
					credentials.WinRemote.Password)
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
