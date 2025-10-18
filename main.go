package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Richtermnd/OJ/runner"
	"github.com/Richtermnd/OJ/tasks"
)

var (
	solutionFile string
	task         string
)

func init() {
	flag.StringVar(&solutionFile, "solution", "solution file", "")
	flag.StringVar(&task, "task", "task", "")
	flag.Parse()
	if solutionFile == "" {
		fmt.Fprintln(os.Stderr, "solution file not provided")
		os.Exit(1)
	}
	if solutionFile == "" {
		fmt.Fprintln(os.Stderr, "task not provided")
		os.Exit(1)
	}
}

func loadCode(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read solution file: %v\n", err)
		os.Exit(1)
	}
	return string(data)
}

func run() {
	code := loadCode(solutionFile)
	t, err := tasks.LoadTask(task)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	r := runner.NewPythonRunner()
	res := tasks.Judge(ctx, r, t, code)
	if res.Failed {
		rep := res.FailedTest.Report()
		fmt.Println(rep)
	} else {
		fmt.Println("task passed")
	}
}

func main() {
	run()
}
