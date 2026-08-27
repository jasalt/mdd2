# Glojure + gomarkdown comparison

This directory contains two validators run as Glojure source. Both exercise
Glojure's Go interop with
[`github.com/gomarkdown/markdown`](https://pkg.go.dev/github.com/gomarkdown/markdown),
build a Markdown AST, and walk fenced `ast.CodeBlock` nodes:

- `mdd2.glj` sends each `d2` block to an external `d2 --check -` process;
- `mdd2-native-d2.glj` calls `github.com/d2lang/d2/d2lib.Parse` in process,
  matching the primary native Go project at the repository root.

## Requirements

- Go 1.25 or newer (`d2` v0.8.1 sets the effective minimum)
- `d2` on `PATH` only for the subprocess-based `mdd2.glj` comparison

## Build the custom `glj`

A stock `glj` does not expose third-party Go packages. This directory therefore
includes generated package maps and small custom Glojure launchers:

```sh
# gomarkdown plus external d2 command
go build -trimpath -ldflags='-s -w' -o mdd2-glj ./cmd/glj

# gomarkdown plus D2's in-process Go parser
go build -trimpath -ldflags='-s -w' -o mdd2-glj-native-d2 ./cmd/glj-native-d2
```

The generated map is committed for reproducibility. Regenerate it after
changing the Go dependencies with:

```sh
GOOS="$(go env GOOS)" GOARCH="$(go env GOARCH)" \
  go run github.com/glojurelang/glojure/cmd/gen-import-interop \
  -packages=github.com/gomarkdown/markdown,github.com/gomarkdown/markdown/ast,github.com/gomarkdown/markdown/parser \
  > interop/imports.go

GOOS="$(go env GOOS)" GOARCH="$(go env GOARCH)" \
  go run github.com/glojurelang/glojure/cmd/gen-import-interop \
  -packages=github.com/gomarkdown/markdown,github.com/gomarkdown/markdown/ast,github.com/gomarkdown/markdown/parser,github.com/d2lang/d2/d2lib \
  > interopd2/imports.go

gofmt -w interop/imports.go interopd2/imports.go
```

## Run

```sh
./mdd2-glj mdd2.glj [FILE]
./mdd2-glj-native-d2 mdd2-native-d2.glj [FILE]
```

With no file, either program prints help. The native-D2 version has no runtime
dependency on the `d2` executable.

## Benchmark

The benchmark matches the other platform comparisons: it measures the
no-argument/help path, including Glojure startup and source loading, but no
Markdown parsing, D2 parsing, or D2 subprocess:

```sh
for i in $(seq 1 10); do
  /usr/bin/time -f '%e %U %S %M' ./mdd2-glj mdd2.glj >/dev/null
  /usr/bin/time -f '%e %U %S %M' \
    ./mdd2-glj-native-d2 mdd2-native-d2.glj >/dev/null
done
```

For binary size:

```sh
stat -c '%s bytes %n' mdd2-glj mdd2-glj-native-d2
```
