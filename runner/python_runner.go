package runner

import (
	"context"
	"io"
	"os/exec"
)

type PythonRunner struct{}

func NewPythonRunner() *PythonRunner {
	return &PythonRunner{}
}

func (r *PythonRunner) Run(ctx context.Context, code string, input io.Reader) ExecResult {
	cmd := exec.CommandContext(ctx, "python3", "-c", code)
	cmd.Stdin = input
	res := initExecResult(cmd)
	select {
	case <-ctx.Done():
		res.Error = ErrorTimeout
	case err := <-waitWrapper(cmd.Run):
		res.Error = err
	}
	return res
}
