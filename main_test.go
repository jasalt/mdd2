package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/d2lang/d2/d2lib"
)

func TestD2Blocks(t *testing.T) {
	source := []byte("# Diagram\n\n```d2 title=demo\nx -> y\n```\n\n~~~go\nignored\n~~~\n\n~~~D2\na: b\n~~~\n")
	blocks, err := d2Blocks(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2", len(blocks))
	}
	if blocks[0].line != 3 || blocks[0].source != "x -> y\n" {
		t.Errorf("first block = %#v", blocks[0])
	}
	if blocks[1].line != 11 || blocks[1].source != "a: b\n" {
		t.Errorf("second block = %#v", blocks[1])
	}
}

func TestD2BlocksIgnoresMissingInfo(t *testing.T) {
	blocks, err := d2Blocks([]byte("```\nplain\n```\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 0 {
		t.Fatalf("got %d blocks, want none", len(blocks))
	}
}

func TestValidateMarkdown(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.md")
	if err := os.WriteFile(valid, []byte("```d2\nx -> y\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validateMarkdown(context.Background(), valid); err != nil {
		t.Fatalf("valid document: %v", err)
	}

	invalid := filepath.Join(dir, "invalid.md")
	if err := os.WriteFile(invalid, []byte("before\n\n```d2\nx ->\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validateMarkdown(context.Background(), invalid); err == nil {
		t.Fatal("invalid document unexpectedly passed")
	}
}

func TestPrintD2ErrorMapsMarkdownPosition(t *testing.T) {
	_, err := d2lib.Parse(context.Background(), "x ->", nil)
	if err == nil {
		t.Fatal("invalid D2 unexpectedly passed")
	}

	read, write, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	oldStderr := os.Stderr
	os.Stderr = write
	printD2Error("doc.md", d2Block{line: 10}, err)
	_ = write.Close()
	os.Stderr = oldStderr

	var output bytes.Buffer
	if _, pipeErr = output.ReadFrom(read); pipeErr != nil {
		t.Fatal(pipeErr)
	}
	_ = read.Close()
	if got, want := output.String(), "doc.md:11:1: connection missing destination\n"; got != want {
		t.Fatalf("diagnostic = %q, want %q", got, want)
	}
}

func TestRunHelpAndArguments(t *testing.T) {
	if code := run(context.Background(), nil); code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	if code := run(context.Background(), []string{"one", "two"}); code != 2 {
		t.Fatalf("bad arguments exit = %d", code)
	}
}
