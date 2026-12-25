package main

import (
	"flag"
	"fmt"
	"os"
	"retlinx/ops/rtremote-cmd/internal/config"
	"strings"
)

func exitUsageError(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\nRun '%s -h' for usage.\n", msg, os.Args[0])
	os.Exit(2) // Standard exit code for CLI flag/usage errors
}

type CommonFlags struct {
	Target     *string
	UseSSH     *bool
	UseWinRM   *bool
	TargetFile *string
	CredsFile  *string
}

type RuntimeContext struct {
	Targets []Target
	Creds   *config.Credentials
}

func RegisterCommonFlags(fs *flag.FlagSet) *CommonFlags {
	return &CommonFlags{
		Target:     fs.String("target", "", "target host IP or hostname"),
		UseSSH:     fs.Bool("ssh", false, "connect via SSH (required with -target)"),
		UseWinRM:   fs.Bool("winrm", false, "connect via WinRM (required with -target)"),
		TargetFile: fs.String("targets", "", "path to CSV file of targets (format: host,protocol)"),
		CredsFile:  fs.String("creds", "credentials.json", "path to JSON credentials file"),
	}
}

// ValidateAndInit checks target flags, loads targets, resolves credentials, and unlocks SSH keys.
func (cf *CommonFlags) ValidateAndInit() (*RuntimeContext, error) {
	if (*cf.Target == "") == (*cf.TargetFile == "") {
		return nil, fmt.Errorf("specify either -target or -targets, but not both")
	}

	if *cf.Target != "" && *cf.UseSSH == *cf.UseWinRM {
		return nil, fmt.Errorf("specify either -ssh or -winrm when using -target")
	}

	if *cf.TargetFile != "" && (*cf.UseSSH || *cf.UseWinRM) {
		return nil, fmt.Errorf("-ssh and -winrm cannot be used with -targets (protocol is read from the CSV)")
	}

	// 1. Load targets and detect which protocols are needed
	var ssh = *cf.UseSSH
	var winrm = *cf.UseWinRM
	var targetServer []Target
	var err error
	if *cf.TargetFile != "" {
		targetServer, ssh, winrm, err = loadServers(*cf.TargetFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to load host from %s: %v\n", *cf.TargetFile, err)
			os.Exit(2)
		}
	} else {
		if ssh {
			targetServer = append(targetServer, Target{Host: strings.TrimSpace(*cf.Target), Protocol: "ssh"})
		} else if winrm {
			targetServer = append(targetServer, Target{Host: strings.TrimSpace(*cf.Target), Protocol: "winrm"})
		} else {
			fmt.Fprintf(os.Stderr, "Error: unknown protocol\n")
			os.Exit(2)
		}
	}

	// 2. Resolve credentials (JSON file -> Env vars -> Interactive prompts)
	creds, err := config.ResolveCredentials(*cf.CredsFile, ssh, winrm)
	if err != nil {
		return nil, err
	}

	return &RuntimeContext{
		Targets: targetServer,
		Creds:   creds,
	}, nil
}
