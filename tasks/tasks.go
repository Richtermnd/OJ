package tasks

import (
	"fmt"
	"os"
	"path"
)

type Test struct {
	Name   string
	Input  string
	Output string
}

type Task struct {
	Desc  string
	Tests []Test
}

func loadTest(name string) (Test, error) {
	input, err := os.ReadFile(path.Join(name, "input.txt"))
	if err != nil {
		return Test{}, err
	}
	output, err := os.ReadFile(path.Join(name, "output.txt"))
	if err != nil {
		return Test{}, err
	}
	return Test{
		Name:   name,
		Input:  string(input),
		Output: string(output),
	}, nil
}

func loadTests(testsDir string) ([]Test, error) {
	testsDir = path.Join(testsDir, "tests")
	dir, err := os.ReadDir(testsDir)
	if err != nil {
		return []Test{}, fmt.Errorf("failed to read %s directory: %v", testsDir, err)
	}
	var tests []Test
	for _, dirEntry := range dir {
		testDir := path.Join(testsDir, dirEntry.Name())
		test, err := loadTest(testDir)
		if err != nil {
			return nil, err
		}
		tests = append(tests, test)

	}
	return tests, nil
}

func LoadTask(name string) (Task, error) {
	const tasksDir = "./tests_tasks" // TODO: get tasks dir from env
	if tasksDir == "" {
		return Task{}, fmt.Errorf("can't find tasks")
	}
	taskDir := path.Join(tasksDir, name)
	desc, err := os.ReadFile(path.Join(taskDir, "description.md"))
	if err != nil {
		return Task{}, err
	}
	tests, err := loadTests(taskDir)
	if err != nil {
		return Task{}, err
	}
	return Task{
		Desc:  string(desc),
		Tests: tests,
	}, nil
}
