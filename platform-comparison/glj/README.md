# Glojure + gomarkdown comparison

This implementation runs the validator as Glojure source and exercises
Glojure's Go interop with
[`github.com/gomarkdown/markdown`](https://pkg.go.dev/github.com/gomarkdown/markdown).
The Markdown parser builds an AST; the Glojure program walks fenced
`ast.CodeBlock` nodes and sends each `d2` block to `d2 --check -`.

## Requirements

- Go 1.24 or newer
- `d2` on `PATH` for validation

## Build the custom `glj`

A stock `glj` does not expose third-party Go packages. This directory therefore
includes a generated package map in `interop/imports.go` and a small custom
Glojure launcher that imports it.

```sh
go build -trimpath -ldflags='-s -w' -o mdd2-glj ./cmd/glj
```

The generated map is committed for reproducibility. Regenerate it after
changing the Go dependencies with:

```sh
GOOS="$(go env GOOS)" GOARCH="$(go env GOARCH)" \
  go run github.com/glojurelang/glojure/cmd/gen-import-interop \
  -packages=github.com/gomarkdown/markdown,github.com/gomarkdown/markdown/ast,github.com/gomarkdown/markdown/parser \
  > interop/imports.go
gofmt -w interop/imports.go
```

## Run

```sh
./mdd2-glj mdd2.glj [FILE]
```

With no file, the program prints help.

## Benchmark

The benchmark matches the other platform comparisons: it measures the
no-argument/help path, including Glojure startup and source loading, but no
Markdown parsing or D2 subprocess:

```sh
for i in $(seq 1 10); do
  /usr/bin/time -f '%e %U %S %M' ./mdd2-glj mdd2.glj >/dev/null
done
```

For binary size:

```sh
stat -c '%s bytes' mdd2-glj
```
