package client

import "context"

type ScriptRunner interface {
	RunScript(ctx context.Context, scriptContent []byte) (stdout, stderr string, exitCode int, err error)
	Close() error
}
