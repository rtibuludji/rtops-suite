package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

type Credentials struct {
	SSH       SSH       `json:"ssh"`
	WinRemote WinRemote `json:"winrm"`
}

type SSH struct {
	Username   string `json:"username,omitempty"`
	Password   string `json:"password,omitempty"`
	PrivateKey string `json:"private_key,omitempty"`
	Passphrase string `json:"passphrase,omitempty"`
	Port       int    `json:"port,omitempty"`
}

type WinRemote struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Port     int    `json:"port,omitempty"`
	Tls      bool   `json:"tls,omitempty"`
	Insecure bool   `json:"insecure,omitempty"`
	CACert   string `json:"ca_cert,omitempty"`
}

func ResolveCredentials(path string, useSSH, useWinRemote bool) (*Credentials, error) {
	creds := &Credentials{}

	// #1. load the credentials
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("Error -> read credentials file: %w", err)
			}
		} else {
			if err := json.Unmarshal(data, creds); err != nil {
				return nil, fmt.Errorf("Error -> parse credentials JSON: %w", err)
			}
		}
	}

	// Step 2: Fill missing values from Environment Variables
	applyEnvOverrides(creds)

	// Apply default ports
	if creds.SSH.Port == 0 {
		creds.SSH.Port = 22
	}

	if creds.WinRemote.Port == 0 {
		if creds.WinRemote.Tls {
			creds.WinRemote.Port = 5986
		} else {
			creds.WinRemote.Port = 5985
		}
	}

	// Step 3: Prompt interactively for any still-missing required credentials
	if useSSH {
		if err := promptMissingSSH(&creds.SSH); err != nil {
			return nil, err
		}
	}

	if useWinRemote {
		if err := promptMissingWinRM(&creds.WinRemote); err != nil {
			return nil, err
		}
	}

	return creds, nil
}

func applyEnvOverrides(c *Credentials) {
	if c.SSH.Username == "" {
		c.SSH.Username = os.Getenv("RTREMOTE_CMD_SSH_USER")
	}

	if c.SSH.Password == "" {
		c.SSH.Password = os.Getenv("RTREMOTE_CMD_SSH_PASS")
	}

	if c.SSH.PrivateKey == "" {
		c.SSH.PrivateKey = os.Getenv("RTREMOTE_CMD_SSH_KEY")
	}

	if c.SSH.Passphrase == "" {
		c.SSH.Passphrase = os.Getenv("RTREMOTE_CMD_SSH_PASSPHRASE")
	}

	if c.WinRemote.Username == "" {
		c.WinRemote.Username = os.Getenv("RTREMOTE_CMD_WINRM_USER")
	}

	if c.WinRemote.Password == "" {
		c.WinRemote.Password = os.Getenv("RTREMOTE_CMD_WINRM_PASS")
	}
}

func promptMissingSSH(ssh *SSH) error {
	if ssh.Username == "" {
		val, err := promptText("SSH Username: ")
		if err != nil {
			return err
		}
		ssh.Username = val

		if ssh.PrivateKey == "" {
			val, err := promptSecret("SSH Password: ")
			if err != nil {
				return err
			}
			ssh.Password = val
		}
	}

	if ssh.PrivateKey != "" && ssh.Passphrase == "" {
		val, err := promptSecret("SSH Key Passphrase: ")
		if err != nil {
			return err
		}
		ssh.Passphrase = val
	}

	return nil
}

func promptMissingWinRM(win *WinRemote) error {
	if win.Username == "" {
		val, err := promptText("WinRM Username: ")
		if err != nil {
			return err
		}
		win.Username = val

		if win.Password == "" {
			val, err := promptSecret("WinRM Password: ")
			if err != nil {
				return err
			}
			win.Password = val
		}
	}

	if win.Insecure && win.CACert != "" {
		return fmt.Errorf("winrm.insecure and winrm.ca_cert cannot be used together")
	}

	return nil
}

func promptText(label string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("missing required credential and stdin is not an interactive terminal")
	}

	fmt.Fprint(os.Stderr, label)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read input: %w", err)
	}

	val := strings.TrimSpace(line)
	if val == "" {
		return "", fmt.Errorf("input cannot be empty")
	}

	return val, nil
}

func promptSecret(label string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("missing required password and stdin is not an interactive terminal")
	}

	fmt.Fprint(os.Stderr, label)
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr) // Print newline after hidden input
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}

	val := string(raw)
	if val == "" {
		return "", fmt.Errorf("password cannot be empty")
	}

	return val, nil
}
