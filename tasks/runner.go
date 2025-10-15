package tasks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Richtermnd/OJ/runner"
)

type TestResult struct {
	Test       Test
	Failed     bool
	ExecResult runner.ExecResult
}

func (tr *TestResult) Report() string {
	b := new(bytes.Buffer)

	if err := tr.ExecResult.Error; err == nil {
		expected := tr.Test.Output
		got := tr.ExecResult.Stdout()
		if expected != got {
			fmt.Fprintf(b, "Wrong answer\n")
			fmt.Fprintf(b, "input: %s\n", tr.Test.Input)
			fmt.Fprintf(b, "expected: %s\n", expected)
			fmt.Fprintf(b, "got: %s\n", got)
			return b.String()
		} else {
			return "test passed"
		}
	} else {
		if errors.Is(err, runner.ErrorTimeout) {
			fmt.Fprintln(b, "Timeout error")
			return b.String()
		}
		if errors.Is(err, runner.ErrorRuntime) {
			fmt.Fprintln(b, "Runtime error")
			fmt.Fprintln(b, tr.ExecResult.Stderr())
			return b.String()
		}
		if errors.Is(err, runner.ErrorCompileTime) {
			fmt.Fprintln(b, "Compilation error")
			fmt.Fprintln(b, tr.ExecResult.Stderr())
			return b.String()
		}
	}
	return "UNKNOWN ERROR"
}

type JudgeResult struct {
	Task       Task
	Failed     bool
	FailedTest TestResult // not empty when Passed is false
}

func Judge(ctx context.Context, runner runner.Runner, task Task, code string) JudgeResult {
	var res JudgeResult
	for _, test := range task.Tests {
		execResult := runner.Run(ctx, code, strings.NewReader(test.Input))
		// fmt.Printf("execResult: %+v\n", execResult)
		tr := getTestResult(test, execResult)
		if tr.Failed {
			res.Failed = true
			res.FailedTest = tr
			return res
		}
	}
	return res
}

func getTestResult(test Test, er runner.ExecResult) TestResult {
	var tr TestResult
	tr.ExecResult = er
	tr.Test = test
	if er.Error != nil {
		tr.Failed = true
		return tr
	}
	output := er.Stdout()
	if test.Output != output {
		tr.Failed = true
	}
	return tr
}
