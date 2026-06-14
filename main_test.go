package main

import (
	"errors"
	"os"
	"testing"
)

func TestRootCommandAcceptsFileTarget(t *testing.T) {
	file := writeTempFile(t)

	options := executeCommand(t, file, "needle")

	if options.Path != file {
		t.Fatalf("Path = %q, want %q", options.Path, file)
	}
	if options.Query != "needle" {
		t.Fatalf("Query = %q, want %q", options.Query, "needle")
	}
	if options.Method != SearchMethodBasic {
		t.Fatalf("Method = %q, want %q", options.Method, SearchMethodBasic)
	}
	if options.TargetKind != SearchTargetFile {
		t.Fatalf("TargetKind = %q, want %q", options.TargetKind, SearchTargetFile)
	}
}

func TestRootCommandAcceptsDirectoryTarget(t *testing.T) {
	dir := t.TempDir()

	options := executeCommand(t, dir, "needle")

	if options.Path != dir {
		t.Fatalf("Path = %q, want %q", options.Path, dir)
	}
	if options.TargetKind != SearchTargetDirectory {
		t.Fatalf("TargetKind = %q, want %q", options.TargetKind, SearchTargetDirectory)
	}
}

func TestRootCommandAcceptsBasicMethod(t *testing.T) {
	file := writeTempFile(t)

	options := executeCommand(t, "--method", "basic", file, "needle")

	if options.Method != SearchMethodBasic {
		t.Fatalf("Method = %q, want %q", options.Method, SearchMethodBasic)
	}
}

func TestRootCommandRejectsUnknownMethod(t *testing.T) {
	file := writeTempFile(t)

	err := executeCommandError("--method", "optimised", file, "needle")

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRootCommandRejectsMissingArgs(t *testing.T) {
	err := executeCommandError(t.TempDir())

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRootCommandRejectsNonexistentPath(t *testing.T) {
	err := executeCommandError("does-not-exist", "needle")

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRootCommandRejectsEmptyQuery(t *testing.T) {
	file := writeTempFile(t)

	err := executeCommandError(file, "")

	if err == nil {
		t.Fatal("expected error")
	}
}

func executeCommand(t *testing.T, args ...string) SearchOptions {
	t.Helper()

	var got SearchOptions
	cmd := newRootCommand(func(options SearchOptions) error {
		got = options
		return nil
	})
	cmd.SetArgs(args)
	cmd.SetOut(discardWriter{})
	cmd.SetErr(discardWriter{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return got
}

func executeCommandError(args ...string) error {
	runnerErr := errors.New("runner should not be called")
	cmd := newRootCommand(func(options SearchOptions) error {
		return runnerErr
	})
	cmd.SetArgs(args)
	cmd.SetOut(discardWriter{})
	cmd.SetErr(discardWriter{})

	err := cmd.Execute()
	if errors.Is(err, runnerErr) {
		return nil
	}

	return err
}

func writeTempFile(t *testing.T) string {
	t.Helper()

	file := t.TempDir() + "/document.txt"
	if err := os.WriteFile(file, []byte("needle\n"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	return file
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) {
	return len(p), nil
}
