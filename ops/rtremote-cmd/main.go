package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

var (
	version = "var"
	commit  = "none"
	build   = "none"
)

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
	sshUser := flag.String("ssh-user", os.Getenv("SSH_USER"), "SSH username")
	sshPass := flag.String("ssh-pass", os.Getenv("SSH_PASS"), "SSH password")
	sshKey := flag.String("ssh-key", os.Getenv("SSH_PASS"), "SSH private key path")

	winRmFlag := flag.Bool("winrm", false, "Using WinRM")
	winRmUser := flag.String("win-user", os.Getenv("WIN_USER"), "WinRM username")
	winRmPass := flag.String("win-pass", os.Getenv("WIN_PASS"), "WinRM password")
	winRmHTTPS := flag.Bool("win-https", false, "Use HTTPS (5986) for WinRM")

	concurrency := flag.Int("concurrency", 10, "Max concurrent hosts")
	timeout := flag.Duration("timeout", 60*time.Second, "Per-host execution timeout")

	flag.Parse()
	if (*servers == "" && *server == "") || (*servers != "" && *server != "") {
		fmt.Fprintln(os.Stderr, "Error: specify exactly one of -servers or -server")
		flag.Usage()
		os.Exit(1)
	}

	var targets []Target
	var err error
	var needSSH, needWinRm bool

	if *servers != "" {
		if *sshFlag || *winRmFlag {
			fmt.Fprintln(os.Stderr, "Error: -ssh and -winrm cannot be used with -servers (OS is read from CSV)")
			flag.Usage()
			os.Exit(1)
		}
		targets, needSSH, needWinRm, err = loadServers(*servers)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to load servers: %v\n", err)
			os.Exit(1)
		}
	} else {
		if *sshFlag == *winRmFlag {
			fmt.Fprintln(os.Stderr, "Error: specify exactly one of -ssh or -winrm with -server")
			flag.Usage()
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
			os.Exit(1)
		}
		if *sshPass == "" && *sshKey == "" {
			fmt.Fprintln(os.Stderr, "Error: -ssh-pass (SSH_PASS) or -ssh-key (SSH_KEY) is required for SSH targets")
			os.Exit(1)
		}
	}

	if needWinRm {
		if strings.TrimSpace(*winRmUser) == "" {
			fmt.Fprintln(os.Stderr, "Error: -win-user (or WINRM_USER) cannot be empty")
			os.Exit(1)
		}
		if *winRmPass == "" {
			fmt.Fprintln(os.Stderr, "Error: -win-pass (or WINRM_PASS) is required for WinRM targets")
			os.Exit(1)
		}
	}

}
