package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wzshiming/gotype"
)

// TestMain runs main instead of the tests when the test binary is started
// by runCommand, so that the command can be tested as a whole.
func TestMain(m *testing.M) {
	if os.Getenv("PKGIMPORT_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// runCommand runs pkgimport with args and returns its outputs and exit code.
func runCommand(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), "PKGIMPORT_RUN_MAIN=1")
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), code
}

func TestCommandStdout(t *testing.T) {
	stdout, stderr, code := runCommand(t, "-i", "./testdata/sample")
	if code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "sample.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if stdout != string(want) {
		t.Errorf("stdout differs from sample.golden:\n%s", stdout)
	}
}

func TestCommandOutputFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "sample.go")
	stdout, stderr, code := runCommand(t, "-i", "./testdata/sample", "-p", "renamed", "-o", out)
	if code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing when -o is given", stdout)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := generate(gotype.NewImporter(), "./testdata/sample", "renamed", out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("written file differs from generate:\n%s", got)
	}
}

func TestCommandErrors(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		code   int
		stderr string
	}{
		{"no input", nil, 2, "-i"},
		{"unknown flag", []string{"-x"}, 2, "-x"},
		{"missing package", []string{"-i", "./testdata/does-not-exist"}, 1, "does-not-exist"},
		{"unwritable output", []string{"-i", "./testdata/sample", "-o", filepath.Join(t.TempDir(), "missing", "out.go")}, 1, "out.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runCommand(t, tt.args...)
			if code != tt.code {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.code, stderr)
			}
			if !strings.Contains(stderr, tt.stderr) {
				t.Errorf("stderr = %q, want it to mention %q", stderr, tt.stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing on error", stdout)
			}
		})
	}
}
