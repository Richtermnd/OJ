package runner

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
)

var (
	ErrorTimeout     = errors.New("timeout error")
	ErrorRuntime     = errors.New("timeout error")
	ErrorCompileTime = errors.New("timeout error")
)

type ExecResult struct {
	cmd    *exec.Cmd
	stdout *bytes.Buffer
	stderr *bytes.Buffer
	Error  error
}

func initExecResult(cmd *exec.Cmd) ExecResult {
	var res ExecResult
	res.cmd = cmd
	res.stdout = new(bytes.Buffer)
	res.stderr = new(bytes.Buffer)

	cmd.Stderr = res.stderr
	cmd.Stdout = res.stdout
	return res
}

func (er *ExecResult) Stdout() string {
	return er.stdout.String()
}

func (er *ExecResult) Stderr() string {
	return er.stderr.String()
}

type Runner interface {
	Run(ctx context.Context, code string, input io.Reader) ExecResult
}

func waitWrapper(f func() error) <-chan error {
	ch := make(chan error)
	go func() {
		ch <- f()
	}()
	return ch
}
