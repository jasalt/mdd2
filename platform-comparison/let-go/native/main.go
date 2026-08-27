package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/d2lang/d2/d2lib"
	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/parser"
	"github.com/nooga/let-go/pkg/api"
	"github.com/nooga/let-go/pkg/rt"
	"github.com/nooga/let-go/pkg/vm"
)

func markdownD2Blocks(source string) []string {
	input := []byte(source)
	doc := markdown.Parse(input, parser.New())
	blocks := make([]string, 0)
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if !entering {
			return ast.GoToNext
		}
		code, ok := node.(*ast.CodeBlock)
		if !ok || !code.IsFenced {
			return ast.GoToNext
		}
		info := strings.Fields(string(code.Info))
		if len(info) == 0 || !strings.EqualFold(info[0], "d2") {
			return ast.GoToNext
		}
		blocks = append(blocks, string(code.Literal))
		return ast.GoToNext
	})
	return blocks
}

func parseD2(source string) error {
	_, err := d2lib.Parse(context.Background(), source, nil)
	return err
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}

func exit(code int) {
	os.Exit(code)
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func registerBindings() {
	// These are the let-go equivalent of generated external-package bindings:
	// the namespaces expose the real Go package entry points, while the small
	// adapters make the Markdown/D2 APIs convenient for the .lg program.
	gomarkdown := vm.NewNamespace("gomarkdown")
	gomarkdown.Def("parse", vm.MustBox(markdown.Parse))
	gomarkdown.Def("d2-blocks", vm.MustBox(markdownD2Blocks))
	rt.RegisterNS(gomarkdown)

	parserNS := vm.NewNamespace("gomarkdown.parser")
	parserNS.Def("new", vm.MustBox(parser.New))
	rt.RegisterNS(parserNS)

	d2 := vm.NewNamespace("d2lib")
	d2.Def("parse", vm.MustBox(parseD2))
	rt.RegisterNS(d2)

	host := vm.NewNamespace("mdd2.host")
	host.Def("read-file", vm.MustBox(readFile))
	host.Def("error-text", vm.MustBox(errorText))
	host.Def("exit", vm.MustBox(exit))
	rt.RegisterNS(host)
}

func main() {
	registerBindings()
	lg, err := api.NewLetGo("mdd2-native", api.WithStdout(os.Stdout), api.WithStderr(os.Stderr))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: mdd2-let-go-native <script> [FILE]")
		os.Exit(2)
	}
	script, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	rt.SetCommandLineArgs(os.Args[2:])
	if _, err := lg.Run("(do " + string(script) + "\n)"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
