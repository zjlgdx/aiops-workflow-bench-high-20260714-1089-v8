package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAddPersistsTrimmedTitlesAndListPrintsTodosInIDOrder(t *testing.T) {
	database := filepath.Join(t.TempDir(), "todos.json")

	first := runCLI(t, database, "add", "  Buy milk  ")
	assertResult(t, first, 0, "added 1\n", "")

	second := runCLI(t, database, "add", "Walk dog")
	assertResult(t, second, 0, "added 2\n", "")

	listed := runCLI(t, database, "list")
	assertResult(t, listed, 0, "1\tactive\tBuy milk\n2\tactive\tWalk dog\n", "")
}

func TestAddRejectsEmptyTitleWithoutModifyingDatabase(t *testing.T) {
	database := filepath.Join(t.TempDir(), "todos.json")
	assertResult(t, runCLI(t, database, "add", "Keep me"), 0, "added 1\n", "")

	before, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database before rejected add: %v", err)
	}

	rejected := runCLI(t, database, "add", " \t\n ")
	assertResult(t, rejected, 1, "", "title must not be empty\n")

	after, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after rejected add: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("rejected add modified database:\nbefore: %q\nafter:  %q", before, after)
	}
}

func TestIDsRemainMonotonicAcrossSeparateInvocations(t *testing.T) {
	database := filepath.Join(t.TempDir(), "todos.json")

	assertResult(t, runCLI(t, database, "add", "First"), 0, "added 1\n", "")
	assertResult(t, runCLI(t, database, "add", "Second"), 0, "added 2\n", "")
	assertResult(t, runCLI(t, database, "add", "Third"), 0, "added 3\n", "")
}

type cliResult struct {
	exitCode int
	stdout   string
	stderr   string
}

func runCLI(t *testing.T, database string, args ...string) cliResult {
	t.Helper()

	commandArgs := []string{"-test.run=^TestCLIProcess$", "--"}
	commandArgs = append(commandArgs, args...)
	command := exec.Command(os.Args[0], commandArgs...)
	command.Env = append(os.Environ(), "TODO_TEST_CLI=1", "TODO_DB="+database)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr

	err := command.Run()
	exitCode := 0
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			t.Fatalf("run todo %v: %v", args, err)
		}
		exitCode = exitError.ExitCode()
	}

	return cliResult{exitCode: exitCode, stdout: stdout.String(), stderr: stderr.String()}
}

func assertResult(t *testing.T, got cliResult, wantExit int, wantStdout, wantStderr string) {
	t.Helper()
	if got.exitCode != wantExit || got.stdout != wantStdout || got.stderr != wantStderr {
		t.Fatalf("result mismatch:\nexit:   got %d want %d\nstdout: got %q want %q\nstderr: got %q want %q", got.exitCode, wantExit, got.stdout, wantStdout, got.stderr, wantStderr)
	}
}

func TestCLIProcess(t *testing.T) {
	if os.Getenv("TODO_TEST_CLI") != "1" {
		return
	}

	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"todo"}, os.Args[i+1:]...)
			main()
			return
		}
	}
	os.Exit(99)
}
