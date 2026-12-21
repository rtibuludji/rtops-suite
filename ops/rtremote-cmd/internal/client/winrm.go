package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/masterzen/winrm"
)

type WinRMScriptRunner struct {
	client *winrm.Client
}

func NewWinRMScriptRunner(host string, port int, useHTTPS bool, user, pass string) (*WinRMScriptRunner, error) {
	endpoint := winrm.NewEndpoint(host, port, useHTTPS, true, nil, nil, nil, 15*time.Second)

	if useHTTPS {
		params := *winrm.DefaultParameters
		params.TransportDecorator = func() winrm.Transporter { return &winrm.ClientNTLM{} }
		c, err := winrm.NewClientWithParameters(endpoint, user, pass, &params)
		if err != nil {
			return nil, err
		}
		return &WinRMScriptRunner{client: c}, nil
	}

	// For HTTP: try NTLM with message encryption first (default on modern Windows)
	enc, err := winrm.NewEncryption("ntlm")
	if err != nil {
		return nil, err
	}
	encParams := *winrm.DefaultParameters
	encParams.TransportDecorator = func() winrm.Transporter { return enc }
	encClient, err := winrm.NewClientWithParameters(endpoint, user, pass, &encParams)
	if err != nil {
		return nil, err
	}

	// Test creating a shell; if it fails (e.g. server requires unencrypted NTLM), fall back to &winrm.ClientNTLM{}
	sh, testErr := encClient.CreateShell()
	if testErr == nil {
		_ = sh.Close()
		return &WinRMScriptRunner{client: encClient}, nil
	}

	plainParams := *winrm.DefaultParameters
	plainParams.TransportDecorator = func() winrm.Transporter { return &winrm.ClientNTLM{} }
	plainClient, err := winrm.NewClientWithParameters(endpoint, user, pass, &plainParams)
	if err != nil {
		return nil, err
	}

	return &WinRMScriptRunner{client: plainClient}, nil

	// params := *winrm.DefaultParameters
	// if useHTTPS {
	// 	// HTTPS already encrypts the transport; standard ClientNTLM works over TLS
	// 	params.TransportDecorator = func() winrm.Transporter { return &winrm.ClientNTLM{} }
	// } else {
	// 	// HTTP (5985) needs NTLM message encryption unless AllowUnencrypted=true on Windows
	// 	enc, err := winrm.NewEncryption("ntlm")
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	params.TransportDecorator = func() winrm.Transporter { return enc }
	// }

	// client, err := winrm.NewClientWithParameters(endpoint, user, pass, &params)
	// if err != nil {
	// 	return nil, err
	// }
	// return &WinRMScriptRunner{client: client}, nil
}

func (w *WinRMScriptRunner) RunScript(ctx context.Context, scriptContent []byte) (string, string, int, error) {
	clean := bytes.TrimPrefix(scriptContent, []byte{0xEF, 0xBB, 0xBF})
	clean = bytes.ReplaceAll(clean, []byte("\r\n"), []byte("\n"))
	clean = bytes.ReplaceAll(clean, []byte("\n"), []byte("\r\n"))

	fullScript := append([]byte("$ProgressPreference = 'SilentlyContinue'\r\n"), clean...)
	remoteName := fmt.Sprintf("rtremote_%d.ps1", time.Now().UnixNano())

	// 1. Stream the script directly into %TEMP%\rtremote_<id>.ps1 via stdin (no CLI length limit).
	uploadCmd := fmt.Sprintf(
		`powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "$in = [Console]::In.ReadToEnd(); [IO.File]::WriteAllText((Join-Path $env:TEMP '%s'), $in, [Text.Encoding]::UTF8)"`,
		remoteName,
	)
	upOut, upErr, upCode, err := w.runWithStdin(ctx, uploadCmd, bytes.NewReader(fullScript))
	if err != nil {
		return upOut, upErr, upCode, fmt.Errorf("failed uploading script via stdin: %w", err)
	}
	if upCode != 0 {
		return upOut, upErr, upCode, fmt.Errorf("stdin upload exited with %d: %s", upCode, strings.TrimSpace(upErr))
	}

	// 2. Execute the uploaded .ps1 file and always remove it.
	execCmd := fmt.Sprintf(
		`powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "$p = Join-Path $env:TEMP '%s'; try { & $p } finally { Remove-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue }"`,
		remoteName,
	)
	return w.runWithStdin(ctx, execCmd, nil)
}

func (w *WinRMScriptRunner) runWithStdin(ctx context.Context, command string, stdin io.Reader) (string, string, int, error) {
	shell, err := w.client.CreateShell()
	if err != nil {
		return "", "", -1, err
	}
	defer func() { _ = shell.Close() }()

	cmd, err := shell.ExecuteWithContext(ctx, command)
	if err != nil {
		return "", "", -1, err
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(&stdoutBuf, cmd.Stdout)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&stderrBuf, cmd.Stderr)
	}()

	var writeErr error
	if stdin != nil {
		_, writeErr = io.Copy(cmd.Stdin, stdin)
	}
	_ = cmd.Stdin.Close()

	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		_ = cmd.Close()
		wg.Wait()
		return stdoutBuf.String(), stderrBuf.String(), -1, ctx.Err()
	case <-done:
		wg.Wait()
	}

	if writeErr != nil {
		return stdoutBuf.String(), stderrBuf.String(), cmd.ExitCode(), writeErr
	}
	return stdoutBuf.String(), stderrBuf.String(), cmd.ExitCode(), nil
}

func (w *WinRMScriptRunner) Close() error { return nil }
