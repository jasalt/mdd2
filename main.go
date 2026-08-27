package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/d2lang/d2/d2lib"
	"github.com/d2lang/d2/d2parser"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type d2Block struct {
	line   int
	source string
}

func usage(out *os.File) {
	fmt.Fprintln(out, "Usage: mdd2 [options] <markdown-file>")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Validate every fenced d2 code block in a Markdown document.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Arguments:")
	fmt.Fprintln(out, "  <markdown-file>  Markdown document whose D2 code fences will be validated.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Options:")
	fmt.Fprintln(out, "  -h, --help  Show this help")
}

func lineAt(source []byte, offset int) int {
	if offset < 0 {
		offset = 0
	}
	if offset > len(source) {
		offset = len(source)
	}
	return 1 + strings.Count(string(source[:offset]), "\n")
}

func d2Blocks(source []byte) ([]d2Block, error) {
	md := goldmark.New()
	doc := md.Parser().Parse(text.NewReader(source))
	blocks := make([]d2Block, 0)

	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		fence, ok := node.(*ast.FencedCodeBlock)
		if !ok || fence.Info == nil {
			return ast.WalkContinue, nil
		}
		info := strings.Fields(string(fence.Info.Text(source)))
		if len(info) == 0 || !strings.EqualFold(info[0], "d2") {
			return ast.WalkContinue, nil
		}

		lines := fence.Lines()
		var body strings.Builder
		for i := 0; i < lines.Len(); i++ {
			segment := lines.At(i)
			body.Write(segment.Value(source))
		}

		line := lineAt(source, fence.Info.Segment.Start)
		blocks = append(blocks, d2Block{line: line, source: body.String()})
		return ast.WalkContinue, nil
	})
	return blocks, err
}

func printD2Error(path string, block d2Block, err error) {
	var parseError *d2parser.ParseError
	if errors.As(err, &parseError) {
		for _, diagnostic := range parseError.Errors {
			line := block.line + diagnostic.Range.Start.Line + 1
			column := diagnostic.Range.Start.Column + 1
			message := diagnostic.Message
			if _, rest, ok := strings.Cut(message, ": "); ok {
				message = rest
			}
			fmt.Fprintf(os.Stderr, "%s:%d:%d: %s\n", path, line, column, message)
		}
		return
	}

	fmt.Fprintf(os.Stderr, "%s:%d: D2 validation failed\n", path, block.line)
	fmt.Fprintln(os.Stderr, err)
}

func validateMarkdown(ctx context.Context, path string) error {
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	blocks, err := d2Blocks(source)
	if err != nil {
		return err
	}

	failed := false
	for _, block := range blocks {
		_, err := d2lib.Parse(ctx, block.source, nil)
		if err == nil {
			continue
		}
		failed = true
		printD2Error(path, block, err)
	}
	if failed {
		return errors.New("one or more D2 blocks are invalid")
	}

	fmt.Printf("Validated %d D2 code block(s) in %s\n", len(blocks), path)
	return nil
}

func run(ctx context.Context, args []string) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "-h" || args[0] == "--help")) {
		usage(os.Stdout)
		return 0
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Error: expected one Markdown file")
		fmt.Fprintln(os.Stderr)
		usage(os.Stderr)
		return 2
	}
	if err := validateMarkdown(ctx, args[0]); err != nil {
		if err.Error() != "one or more D2 blocks are invalid" {
			fmt.Fprintln(os.Stderr, err)
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}
