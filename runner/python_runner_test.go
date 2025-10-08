package runner_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Richtermnd/OJ/runner"
	"github.com/stretchr/testify/require"
)

func TestPythonRunnerValid(t *testing.T) {
	const code = "print(input())"
	const input = "xdd"
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r := runner.NewPythonRunner()
	res := r.Run(ctx, code, strings.NewReader(input))
	require.Nil(t, res.Error)
	output := strings.TrimSpace(res.Stdout())
	require.Equal(t, "xdd", output)
}

func TestPythonRunnerSyntaxError(t *testing.T) {
	const code = "print(input()"
	const input = "xdd"
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r := runner.NewPythonRunner()
	res := r.Run(ctx, code, strings.NewReader(input))
	require.Error(t, res.Error)
	require.Contains(t, res.Stderr(), "SyntaxError")
}

func TestPythonRunnerTimeout(t *testing.T) {
	const code = "import time;time.sleep(5)"
	const input = "xdd"
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r := runner.NewPythonRunner()
	res := r.Run(ctx, code, strings.NewReader(input))
	require.ErrorIs(t, res.Error, runner.ErrorTimeout)
}
