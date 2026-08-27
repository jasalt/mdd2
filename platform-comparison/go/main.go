// Equivalent minimal Go implementation for CLI startup comparison.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
)

var d2Fence = regexp.MustCompile("(?ms)^\\s*```d2(?:\\s+.*)?\\n(.*?)^\\s*```\\s*$")

func usage() {
	fmt.Println("Usage: mdd2 [options] <markdown-file>")
	fmt.Println()
	fmt.Println("Validate every fenced d2 code block in a Markdown document.")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  <markdown-file>  Markdown document whose D2 code fences will be validated.")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -h, --help  Show this help")
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 || (len(args) == 1 && (args[0] == "-h" || args[0] == "--help")) {
		usage()
		return
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Error: expected one Markdown file")
		usage()
		os.Exit(1)
	}

	markdown, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	blocks := d2Fence.FindAllSubmatchIndex(markdown, -1)
	failed := false
	for _, block := range blocks {
		cmd := exec.Command("d2", "--check", "-")
		cmd.Stdin = bytes.NewReader(markdown[block[2]:block[3]])
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
	fmt.Printf("Validated %d D2 code block(s) in %s\n", len(blocks), args[0])
}
