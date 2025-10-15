package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/Richtermnd/OJ/runner"
	"github.com/Richtermnd/OJ/tasks"
)

func main() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	t, err := tasks.LoadTask("task1")
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	r := runner.NewPythonRunner()
	res := tasks.Judge(ctx, r, t, "print(sum(map(int, input().split())))")
	if res.Failed {
		rep := res.FailedTest.Report()
		fmt.Println(rep)
	} else {
		fmt.Println("task passed")
	}
}
