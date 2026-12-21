package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"retlinx/ops/rtremote-cmd/internal/client"
	"retlinx/ops/rtremote-cmd/internal/output"
)

var (
	version = "var"
	commit  = "none"
	build   = "reditibuludji"
)

func printVersion() {
	fmt.Printf("Version: %s Build: %s-%s\n", version, commit, build)
}

type Target struct {
	IP       string
	Protocol string
}

func loadServers(path string) ([]Target, bool, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, false, err
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, false, false, err
	}

	var targets []Target
	var needSSH, needWinRm bool

	for i, row := range rows {
		if len(row) < 2 {
			continue
		}
		ip := strings.TrimSpace(row[0])
		rawProtocol := strings.ToLower(strings.TrimSpace(row[1]))
		if i == 0 && (ip == "ip" || ip == "host") {
			continue
		}

		var protocol string

		switch rawProtocol {
		case "linux", "ssh":
			protocol = "ssh"
			needSSH = true
		case "windows", "winrm":
			protocol = "winrm"
			needWinRm = true
		default:
			return nil, false, false, fmt.Errorf("row %d (%s): unsupported protocol %q (use ssh or winrm)", i+1, ip, protocol)
		}

		targets = append(targets, Target{IP: ip, Protocol: protocol})
	}
	return targets, needSSH, needWinRm, nil
}

func main() {
	servers := flag.String("servers", "", "Path to servers CSV file (ip,os)")
	server := flag.String("server", "", "Single server IP Address")

	sshFlag := flag.Bool("ssh", false, "Using SSH")
	sshUser := flag.String("ssh-user", os.Getenv("RTREMOTE_CMD_SSH_USER"), "SSH username")
	sshPass := flag.String("ssh-pass", os.Getenv("RTREMOTE_CMD_SSH_PASS"), "SSH password")
	sshKey := flag.String("ssh-key", os.Getenv("RTREMOTE_CMD_SSH_KEY"), "SSH private key path")

	winRmFlag := flag.Bool("winrm", false, "Using WinRM")
	winRmUser := flag.String("win-user", os.Getenv("RTREMOTE_CMD_WIN_USER"), "WinRM username")
	winRmPass := flag.String("win-pass", os.Getenv("RTREMOTE_CMD_WIN_PASS"), "WinRM password")
	winRmHTTPS := flag.Bool("win-https", false, "Use HTTPS (5986) for WinRM")

	concurrency := flag.Int("concurrency", 10, "Max concurrent hosts")
	timeout := flag.Duration("timeout", 60*time.Second, "Per-host execution timeout")

	scriptFile := flag.String("script", "", "script file (autmatically add .sh or .ps1)")
	outputFile := flag.String("output", "output.csv", "Path to output csv file")

	flag.Parse()
	if (*servers == "" && *server == "") || (*servers != "" && *server != "") {
		fmt.Fprintln(os.Stderr, "Error: specify exactly one of -servers or -server")
		flag.Usage()
		printVersion()
		os.Exit(1)
	}

	if *scriptFile == "" {
		fmt.Fprintln(os.Stderr, "Error: specify script file for run in remote")
		flag.Usage()
		printVersion()
		os.Exit(1)
	}

	var targets []Target
	var err error
	var needSSH, needWinRm bool

	if *servers != "" {
		if *sshFlag || *winRmFlag {
			fmt.Fprintln(os.Stderr, "Error: -ssh and -winrm cannot be used with -servers (OS is read from CSV)")
			flag.Usage()
			printVersion()
			os.Exit(1)
		}
		targets, needSSH, needWinRm, err = loadServers(*servers)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to load servers: %v\n", err)
			flag.Usage()
			printVersion()
			os.Exit(1)
		}
	} else {
		if *sshFlag == *winRmFlag {
			fmt.Fprintln(os.Stderr, "Error: specify exactly one of -ssh or -winrm with -server")
			flag.Usage()
			printVersion()
			os.Exit(1)
		}

		var protocol string
		if *sshFlag {
			needSSH = true
			needWinRm = false
			protocol = "ssh"
		} else if *winRmFlag {
			needSSH = false
			needWinRm = true
			protocol = "winrm"
		}
		targets = append(targets, Target{
			IP:       strings.TrimSpace(*server),
			Protocol: protocol,
		})
	}

	if needSSH {
		if strings.TrimSpace(*sshUser) == "" {
			fmt.Fprintln(os.Stderr, "Error: -ssh-user (or SSH_USER) cannot be empty")
			printVersion()
			os.Exit(1)
		}
		if *sshPass == "" && *sshKey == "" {
			fmt.Fprintln(os.Stderr, "Error: -ssh-pass (SSH_PASS) or -ssh-key (SSH_KEY) is required for SSH targets")
			printVersion()
			os.Exit(1)
		}
	}

	if needWinRm {
		if strings.TrimSpace(*winRmUser) == "" {
			fmt.Fprintln(os.Stderr, "Error: -win-user (or WINRM_USER) cannot be empty")
			printVersion()
			os.Exit(1)
		}
		if *winRmPass == "" {
			fmt.Fprintln(os.Stderr, "Error: -win-pass (or WINRM_PASS) is required for WinRM targets")
			printVersion()
			os.Exit(1)
		}
	}

	csvOut, err := output.NewSafeCSVWriter(*outputFile)
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer csvOut.Close()

	sem := make(chan struct{}, *concurrency)
	var wg sync.WaitGroup

	var script []byte
	if needSSH {
		b, err := os.ReadFile(*scriptFile + ".sh")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to read %s.sh: %v\n", *scriptFile, err)
			os.Exit(1)
		}
		script = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	} else if needWinRm {
		b, err := os.ReadFile(*scriptFile + ".ps1")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to read %s.ps1: %v\n", *scriptFile, err)
			os.Exit(1)
		}
		script = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	} else {
		fmt.Fprintf(os.Stderr, "Error: failed to read %s : no support \n", *scriptFile)
		os.Exit(1)
	}

	for _, t := range targets {
		wg.Add(1)
		go func(target Target) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			ctx, cancel := context.WithTimeout(context.Background(), *timeout)
			defer cancel()

			var runner client.ScriptRunner
			var connErr error

			switch target.Protocol {
			case "ssh":
				runner, connErr = client.NewSSHScriptRunner(target.IP, 22, *sshUser, *sshPass, *sshKey)
			case "winrm":
				port := 5985
				if *winRmHTTPS {
					port = 5986
				}
				runner, connErr = client.NewWinRMScriptRunner(target.IP, port, *winRmHTTPS, *winRmUser, *winRmPass)
			default:
				_ = csvOut.WriteRow([]string{target.IP, target.Protocol, "-1", "", "unsupported Protocol"})
				return
			}

			if connErr != nil {
				_ = csvOut.WriteRow([]string{target.IP, target.Protocol, "-1", "", connErr.Error()})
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
				target.IP,
				target.Protocol,
				strconv.Itoa(exitCode),
				stdout,
				stderr,
			})
		}(t)
	}

	wg.Wait()
	fmt.Printf("Done. Results written to %s\n", *outputFile)
	printVersion()
}
