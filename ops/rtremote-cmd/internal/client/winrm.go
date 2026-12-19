package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"time"
	"unicode/utf16"

	"github.com/masterzen/winrm"
)

type WinRMScriptRunner struct {
	client *winrm.Client
}

func NewWinRMScriptRunner(host string, port int, useHTTPS bool, user, pass string) (*WinRMScriptRunner, error) {
	endpoint := winrm.NewEndpoint(host, port, useHTTPS, true, nil, nil, nil, 15*time.Second)
	client, err := winrm.NewClient(endpoint, user, pass)
	if err != nil {
		return nil, err
	}
	return &WinRMScriptRunner{client: client}, nil
}

func (w *WinRMScriptRunner) RunScript(ctx context.Context, scriptContent []byte) (string, string, int, error) {
	encoded := encodePowerShell(string(scriptContent))
	psCmd := fmt.Sprintf("powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -EncodedCommand %s", encoded)

	var stdoutBuf, stderrBuf bytes.Buffer
	exitCode, err := w.client.RunWithContext(ctx, psCmd, &stdoutBuf, &stderrBuf)
	return stdoutBuf.String(), stderrBuf.String(), exitCode, err
}

func (w *WinRMScriptRunner) Close() error { return nil }

func encodePowerShell(script string) string {
	runes := utf16.Encode([]rune(script))
	b := make([]byte, len(runes)*2)
	for i, r := range runes {
		b[i*2] = byte(r)
		b[i*2+1] = byte(r >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
