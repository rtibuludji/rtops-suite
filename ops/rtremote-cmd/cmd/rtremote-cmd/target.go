package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type Target struct {
	Host     string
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

		targets = append(targets, Target{Host: ip, Protocol: protocol})
	}
	return targets, needSSH, needWinRm, nil
}
