package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixturePath(name string) string {
	return filepath.Join("testdata", "examples", name)
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	contents, err := os.ReadFile(fixturePath(name))
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

func captureOutput(t *testing.T, fn func()) (stdout, stderr string) {
	t.Helper()
	stdoutFile, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	stderrFile, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}

	oldStdout, oldStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutFile, stderrFile
	defer func() { os.Stdout, os.Stderr = oldStdout, oldStderr }()

	fn()
	if err := stdoutFile.Close(); err != nil {
		t.Fatal(err)
	}
	if err := stderrFile.Close(); err != nil {
		t.Fatal(err)
	}
	stdoutBytes, err := os.ReadFile(stdoutFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	stderrBytes, err := os.ReadFile(stderrFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(stdoutBytes), string(stderrBytes)
}

func TestD2BlocksFromExamples(t *testing.T) {
	tests := []struct {
		name        string
		wantLines   []int
		wantSources []string
	}{
		{
			name:      "valid.md",
			wantLines: []int{5, 20},
			wantSources: []string{
				"direction: right\nclient: Client\nserver: Server\nclient -> server: Request\n",
				"users -> api -> database\n",
			},
		},
		{
			name:        "no-d2.md",
			wantLines:   []int{},
			wantSources: []string{},
		},
		{
			name:      "nested.md",
			wantLines: []int{8},
			wantSources: []string{
				"left -> right\n",
			},
		},
		{
			name:      "long-fence.md",
			wantLines: []int{6, 19},
			wantSources: []string{
				"markdown: |md\n# Example source\n\n```go\nfmt.Println(\"inside Markdown\")\n```\n|\nsource -> markdown: renders\n",
				"left -> right\n",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, err := d2Blocks(readFixture(t, test.name))
			if err != nil {
				t.Fatal(err)
			}
			if len(blocks) != len(test.wantLines) {
				t.Fatalf("got %d blocks, want %d", len(blocks), len(test.wantLines))
			}
			for i, block := range blocks {
				if block.line != test.wantLines[i] {
					t.Errorf("block %d line = %d, want %d", i, block.line, test.wantLines[i])
				}
				if block.source != test.wantSources[i] {
					t.Errorf("block %d source = %q, want %q", i, block.source, test.wantSources[i])
				}
			}
		})
	}
}

func TestValidateMarkdownExamples(t *testing.T) {
	tests := []struct {
		name       string
		wantError  bool
		wantStdout string
		wantStderr string
	}{
		{
			name:       "valid.md",
			wantStdout: "Validated 2 D2 code block(s) in testdata/examples/valid.md\n",
		},
		{
			name:       "no-d2.md",
			wantStdout: "Validated 0 D2 code block(s) in testdata/examples/no-d2.md\n",
		},
		{
			name:       "nested.md",
			wantStdout: "Validated 1 D2 code block(s) in testdata/examples/nested.md\n",
		},
		{
			name:       "long-fence.md",
			wantStdout: "Validated 2 D2 code block(s) in testdata/examples/long-fence.md\n",
		},
		{
			name:      "invalid.md",
			wantError: true,
			wantStderr: strings.Join([]string{
				"testdata/examples/invalid.md:6:1: connection missing destination",
				"testdata/examples/invalid.md:14:1: connection missing destination",
				"",
			}, "\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var validationErr error
			stdout, stderr := captureOutput(t, func() {
				validationErr = validateMarkdown(context.Background(), fixturePath(test.name))
			})
			if (validationErr != nil) != test.wantError {
				t.Fatalf("error = %v, wantError = %v", validationErr, test.wantError)
			}
			if stdout != test.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, test.wantStdout)
			}
			if stderr != test.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr, test.wantStderr)
			}
		})
	}
}

func TestRunHelpAndArguments(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		stdoutPart string
		stderrPart string
	}{
		{name: "no arguments", wantCode: 0, stdoutPart: "Usage: mdd2"},
		{name: "long help", args: []string{"--help"}, wantCode: 0, stdoutPart: "Usage: mdd2"},
		{name: "too many files", args: []string{"one", "two"}, wantCode: 2, stderrPart: "Error: expected one Markdown file"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var code int
			stdout, stderr := captureOutput(t, func() {
				code = run(context.Background(), test.args)
			})
			if code != test.wantCode {
				t.Errorf("exit code = %d, want %d", code, test.wantCode)
			}
			if !strings.Contains(stdout, test.stdoutPart) {
				t.Errorf("stdout %q does not contain %q", stdout, test.stdoutPart)
			}
			if !strings.Contains(stderr, test.stderrPart) {
				t.Errorf("stderr %q does not contain %q", stderr, test.stderrPart)
			}
		})
	}
}
