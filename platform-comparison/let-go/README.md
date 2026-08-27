# let-go comparisons

This directory contains two equivalent Markdown D2 validators.

## External D2 command

`mdd2.lg` is the original portable let-go program. It uses a regular expression
to find fences and runs an installed `d2 --check` command through `os/sh`.

```sh
let-go mdd2.lg [FILE]
let-go -b mdd2 mdd2.lg
```

## gomarkdown + native D2 bindings

`native/` embeds let-go in a custom Go host and registers bindings for the
actual Go packages plus small adapters:

- `gomarkdown/parse` and `gomarkdown.parser/new` expose the real
  `github.com/gomarkdown/markdown` entry points;
- `gomarkdown/d2-blocks` uses those APIs to return the relevant fenced blocks;
- `d2lib/parse` is backed by `github.com/d2lang/d2/d2lib.Parse`;
- `mdd2.host` supplies file reading, error formatting, and process exit.

The let-go program controls argument handling, reporting, and validation flow,
while the bound Go libraries perform Markdown and D2 parsing. This matches the
architecture of the Glojure native-D2 comparison and the primary Go project at
the repository root. No `d2` executable is required at runtime.

Build and run from `native/`:

```sh
cd native
go build -trimpath -ldflags='-s -w' -o mdd2-let-go-native .
./mdd2-let-go-native mdd2-native.lg [FILE]
```

The script path remains explicit so the benchmark includes let-go source
loading, as does the Glojure comparison.

## Benchmark

```sh
for i in $(seq 1 10); do
  /usr/bin/time -f '%e %U %S %M' \
    ./mdd2-let-go-native mdd2-native.lg >/dev/null
done
stat -c '%s bytes' mdd2-let-go-native
```
