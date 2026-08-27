# CLI startup comparison

This comparison measures the no-argument/help path of equivalent Markdown D2
validator CLIs on this development machine. It measures short-lived process
startup and argument/help handling, **not** D2 validation throughput.

## Jolt build

The Jolt executable was built from `platform-comparison/jolt/` with the
persisted build profile in its `deps.edn`:

```clojure
:jolt/build {:opt true
             :tree-shake true}
```

```sh
JOLT_FEATURES=clj,jolt,default jolt build -m mdd2 -o mdd2-shaken
```

`markdown-clj`'s unused `clj-yaml` dependency is excluded. The application does
not enable `:parse-meta?`, and the local `clj-yaml` shim satisfies the required
namespace. This removes the transitive `flatland/ordered` dependency, whose
dynamic `resolve` calls would otherwise prevent Jolt tree shaking.

The successful build reported:

```text
jolt build: tree-shake kept 510 of 914 defs (core 335/670)
jolt build: dropping compiler image (no runtime eval)
```

## Implementations

All measured reference implementations expose the same basic behavior:

- no arguments print usage/help;
- one required Markdown-file argument selects the document to validate;
- fenced `d2` blocks are passed to an external `d2` command;
- a D2 validation failure produces a nonzero exit status.

The new primary Go implementation preserves the CLI behavior but validates with
the embedded D2 parser instead of starting that external command.

At the time of measurement, the Jolt application was the canonical
implementation and reported original Markdown fence lines plus D2 diagnostics.
It has since moved to `platform-comparison/jolt/`; the repository's primary
implementation is now the native Go validator described below. The compact
Babashka, JVM Clojure, Cream, and let-go reference programs use `?` where a
portable source-line position is not available; let-go writes each diagram to a
temporary file because its subprocess API has no stdin option. The historical
measurements below invoke only the help path, so no Markdown file is read and no
`d2` subprocess is started.

| Runtime            | Implementation                             |  Typical help-path wall time |      Peak RSS | Binary size |
|--------------------|--------------------------------------------|-----------------------------:|--------------:|------------:|
| Go 1.26.6          | Equivalent compiled Go program             |   <10 ms (`time` resolution) |   ~2.7–2.9 MB |     ~2.1 MB |
| Go 1.26.6          | Primary Go + embedded D2 parser            |                      ~10 ms¹ |        ~26 MB |      ~19 MB |
| let-go 1.12.2      | Bundled equivalent Clojure dialect program |   <10 ms (`time` resolution) | ~13.4–14.0 MB |      ~20 MB |
| let-go 1.12.2      | let-go + `gomarkdown` + native D2 bindings |                       ~10 ms |     ~37–38 MB |    ~28.8 MB |
| Glojure 0.7.14     | Glojure + `gomarkdown`, external D2        |                       ~10 ms |        ~30 MB |    ~23.4 MB |
| Glojure 0.7.14     | Glojure + `gomarkdown` + native D2 parser  |                       ~20 ms |     ~43–45 MB |    ~42.3 MB |
| Babashka 1.13.219  | Equivalent `babashka.cli` script           |                       ~10 ms |        ~42 MB |         n/a |
| Python 3.14.7      | Equivalent `argparse` script               |                       ~30 ms |        ~16 MB |         n/a |
| Jolt AOT           | `mdd2-shaken`, optimized and tree-shaken   |                  ~160–230 ms |        ~81 MB |      ~11 MB |
| Cream dev          | Equivalent Clojure source program          |     ~430 ms after warm cache |       ~210 MB |     ~225 MB |
| JVM Clojure 1.12.5 | Equivalent Clojure source program          | ~840–860 ms after warm cache |   ~209–227 MB |         n/a |

¹ The primary native row was measured after implementation with D2 v0.8.1 and
goldmark v1.8.2, using the same stripped build flags and help-path command. The
other rows are the original comparison measurements.

The timing commands used `/usr/bin/time`, for example:

```sh
/usr/bin/time -f '%e %U %S %M' ./mdd2-shaken >/dev/null
/usr/bin/time -f '%e %U %S %M' /tmp/mdd2-go >/dev/null
/usr/bin/time -f '%e %U %S %M' /tmp/mdd2-lg >/dev/null
/usr/bin/time -f '%e %U %S %M' bb /tmp/mdd2.clj >/dev/null
/usr/bin/time -f '%e %U %S %M' python3 /tmp/mdd2.py --help >/dev/null
```

## Reference implementations

The source for each historical implementation is retained under
[`platform-comparison/`](README.md). The directory-level README provides the
exact run/build command and its runtime prerequisite. Every reference was
verified both on its no-argument help path and against a temporary Markdown
file containing one valid D2 block.

## Glojure implementation

The [Glojure](https://github.com/glojurelang/glojure) comparison used version
0.7.14 and [`github.com/gomarkdown/markdown`](https://pkg.go.dev/github.com/gomarkdown/markdown).
Generated Glojure package maps expose the parser and AST packages to custom
`glj` executables. Both Glojure programs parse Markdown through the Go library
and walk fenced `ast.CodeBlock` nodes. The first invokes `d2 --check -`; the
second calls `d2lib.Parse` in process and therefore matches the parser architecture
of the primary native Go project in the repository root.

```sh
cd platform-comparison/glj
go build -trimpath -ldflags='-s -w' -o /tmp/mdd2-glj ./cmd/glj
go build -trimpath -ldflags='-s -w' \
  -o /tmp/mdd2-glj-native-d2 ./cmd/glj-native-d2
/usr/bin/time -f '%e %U %S %M' /tmp/mdd2-glj mdd2.glj >/dev/null
/usr/bin/time -f '%e %U %S %M' \
  /tmp/mdd2-glj-native-d2 mdd2-native-d2.glj >/dev/null
```

Ten help-only runs of the external-D2 build were consistently 0.01 seconds at
`/usr/bin/time`'s precision, used approximately 30.0–30.7 MB peak RSS, and the
executable was 23,437,577 bytes. Ten native-D2 runs were consistently 0.02
seconds, used approximately 42.8–44.6 MB peak RSS, and the executable was
42,328,329 bytes. These measurements include Glojure startup and source loading,
but the help path deliberately does not parse Markdown or validate D2. The
native-D2 artifact is larger because it links D2 and its transitive Go packages;
unlike the external-D2 variant, validation requires no `d2` executable on
`PATH` and starts no subprocess per fence.

## let-go implementation

The [let-go](https://github.com/nooga/let-go) comparison used version 1.12.2,
installed with Go 1.26.6 and bundled as a standalone executable:

```sh
GOBIN=/tmp/let-go-bin go install github.com/nooga/let-go@latest
/tmp/let-go-bin/let-go -b /tmp/mdd2-lg /tmp/mdd2.lg
```

The program provides the same required-file/help CLI shape, extracts fenced D2
blocks, and invokes `d2 --check -`. Its bundled help-only runs were below
`/usr/bin/time`'s 10 ms display resolution, with approximately 13.4–14.0 MB
RSS. The bundle is a copy of the let-go runtime with application bytecode
appended, so its approximately 20 MB size is close to the runtime binary rather
than the 2.1 MB Go implementation.

An alternative under `platform-comparison/let-go/native/` embeds let-go in a
custom Go host and registers bindings for gomarkdown and `d2lib.Parse`. Its
`.lg` program retains the CLI and validation control flow, while Markdown AST
extraction and D2 parsing run in the bound Go libraries. Like the Glojure
native-D2 variant and the primary Go project, it requires no external `d2`
executable and starts no subprocess per fence.

```sh
cd platform-comparison/let-go/native
go build -trimpath -ldflags='-s -w' -o /tmp/mdd2-let-go-native .
/usr/bin/time -f '%e %U %S %M' \
  /tmp/mdd2-let-go-native mdd2-native.lg >/dev/null
```

Ten help-only runs were consistently 0.01 seconds at `/usr/bin/time`'s
precision, used approximately 36.6–37.8 MB peak RSS, and the executable was
28,750,089 bytes. The explicit `.lg` argument means these measurements include
let-go source loading, matching the Glojure source-loading measurements.

## Cream baseline versus source loading

Cream's bare native runtime starts quickly:

```sh
/tmp/cream-bin/cream -Scp /tmp -M -e '(println :ok)'
# ~10 ms, ~76 MB RSS
```

However, running the equivalent validator from Clojure source requires runtime
source loading and compilation:

```sh
/tmp/cream-bin/cream -Scp /tmp -M -m mdd2-cream
# ~430 ms after cache warmup, ~210 MB RSS
```

Therefore Cream's advertised single-digit-millisecond startup describes its
prebuilt native runtime, not loading this application from source. A Cream
application precompiled into its native image is a different deployment model
and was not measured here.

## Jolt startup profile

With `JOLT_STARTUP_PROFILE=1`, the tree-shaken Jolt binary showed the cost is
mostly runtime and heap initialization rather than `mdd2/-main`:

```text
scheme app namespaces completed   ~57 ms cumulative
Sbuild_heap                       ~113 ms
scheme-start begin                ~38 ms
entry -main                       ~1 ms
```

This means additional application-level optimization will not materially close
the gap to Babashka for a help-only, short-lived process. Jolt's current
self-contained Chez runtime startup floor dominates this workload.

## Go implementation

The Go comparison used an equivalent program compiled with Go 1.26.6:

```sh
go build -trimpath -ldflags='-s -w' -o /tmp/mdd2-go /tmp/mdd2.go
```

It performs the same command-line validation, Markdown fence matching, and
`d2 --check` subprocess invocation. Its help-only runs were below
`/usr/bin/time`'s 10 ms display resolution and used approximately 2.7–2.9 MB
RSS. This is the expected baseline for a small compiled native CLI.

## Native Go primary implementation

The repository root now contains the production implementation. It uses
[goldmark](https://github.com/yuin/goldmark) to parse CommonMark fences and
D2's `d2lib.Parse` API to validate each D2 block in process. The original small
Go program remains in `platform-comparison/go/` as the subprocess-based startup
baseline, while the original Jolt program is retained in
`platform-comparison/jolt/`.

This changes the deployment and validation trade-off from the historical
benchmark:

- the executable no longer requires `d2` to be installed on `PATH`;
- a document with many diagrams does not pay for one OS process per fence;
- D2 is pinned in `go.mod`, so validation does not vary with the host's D2
  installation;
- Markdown AST source segments map D2 parser diagnostics back to Markdown
  lines and columns;
- tests run without provisioning an external D2 executable.

The cost is a larger binary, a larger Go dependency graph, and slower builds
than the minimal 2.1 MB subprocess frontend. A stripped build measured about
19 MB and its help path about 26 MB RSS, versus 2.1 MB and 2.7–2.9 MB for the
minimal frontend. The native implementation deliberately calls `d2lib.Parse`;
its contract is syntax validation equivalent to `d2 validate`, not diagram
rendering.

## Conclusion

For the measured help-only workload, the minimal Go subprocess frontend had the
smallest native executable and memory footprint and started below the timing
tool's 10 ms resolution. Embedding D2 raised the primary Go artifact to about
19 MB and help-path RSS to about 26 MB while retaining roughly 10 ms startup.
let-go also started below the original timing resolution while
offering a Clojure dialect, at a larger (~20 MB) bundle and roughly 14 MB RSS.
Glojure loaded the source implementation in about 10 ms with roughly 30 MB RSS,
putting it alongside Babashka on this timing tool's displayed startup latency
while directly interoperating with the Go Markdown parser. Jolt's optimized,
tree-shaken AOT executable was
substantially faster and lower-memory than JVM Clojure and Cream source loading,
but did not approach Babashka, let-go, or minimal Go startup cost.

For the actual validator rather than a help-path microbenchmark, native Go is
the preferred architecture: it produces one runtime-independent executable,
avoids per-block subprocess startup, pins parser behavior, and exposes better
source-aware diagnostics. Those operational and correctness benefits outweigh
the larger artifact and build dependency graph. The historical implementations
remain useful as startup and language-runtime references; the root Go program
is the canonical validator going forward.
