# CLI startup comparison

This comparison measures the no-argument/help path of equivalent Markdown D2
validator CLIs on this development machine. It measures short-lived process
startup and argument/help handling, **not** D2 validation throughput.

## Jolt build

The Jolt executable was built with the persisted build profile in `deps.edn`:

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

All implementations expose the same basic behavior:

- no arguments print usage/help;
- one required Markdown-file argument selects the document to validate;
- fenced `d2` blocks are passed to `d2 --check`;
- a D2 validation failure produces a nonzero exit status.

The Jolt application is the canonical implementation and reports original
Markdown fence lines plus D2 diagnostics. The compact Babashka, JVM Clojure,
Cream, and let-go reference programs use `?` where a portable source-line
position is not available; let-go writes each diagram to a temporary file
because its subprocess API has no stdin option. The measurements below invoke
only the help path, so no Markdown file is read and no `d2` subprocess is
started.

| Runtime            | Implementation                             |  Typical help-path wall time |      Peak RSS | Binary size |
|--------------------|--------------------------------------------|-----------------------------:|--------------:|------------:|
| Go 1.26.6          | Equivalent compiled Go program             |   <10 ms (`time` resolution) |   ~2.7–2.9 MB |     ~2.1 MB |
| let-go 1.12.2      | Bundled equivalent Clojure dialect program |   <10 ms (`time` resolution) | ~13.4–14.0 MB |      ~20 MB |
| Babashka 1.13.219  | Equivalent `babashka.cli` script           |                       ~10 ms |        ~42 MB |         n/a |
| Python 3.14.7      | Equivalent `argparse` script               |                       ~30 ms |        ~16 MB |         n/a |
| Jolt AOT           | `mdd2-shaken`, optimized and tree-shaken   |                  ~160–230 ms |        ~81 MB |      ~11 MB |
| Cream dev          | Equivalent Clojure source program          |     ~430 ms after warm cache |       ~210 MB |     ~225 MB |
| JVM Clojure 1.12.5 | Equivalent Clojure source program          | ~840–860 ms after warm cache |   ~209–227 MB |         n/a |

The timing commands used `/usr/bin/time`, for example:

```sh
/usr/bin/time -f '%e %U %S %M' ./mdd2-shaken >/dev/null
/usr/bin/time -f '%e %U %S %M' /tmp/mdd2-go >/dev/null
/usr/bin/time -f '%e %U %S %M' /tmp/mdd2-lg >/dev/null
/usr/bin/time -f '%e %U %S %M' bb /tmp/mdd2.clj >/dev/null
/usr/bin/time -f '%e %U %S %M' python3 /tmp/mdd2.py --help >/dev/null
```

## Reference implementations

The source for each non-Jolt implementation is retained under
[`platform-comparison/`](README.md). The directory-level README provides the
exact run/build command and its runtime prerequisite. Every reference was
verified both on its no-argument help path and against a temporary Markdown
file containing one valid D2 block.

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

## Conclusion

For this short-lived CLI, Go has the smallest measured native executable and
memory footprint and starts below the timing tool's 10 ms resolution. let-go
also starts below that resolution while offering a Clojure dialect, at a larger
(~20 MB) bundle size and roughly 14 MB RSS. Babashka provides the best
Clojure-family startup latency among the established scripting runtimes measured
here. Jolt's optimized, tree-shaken AOT executable is substantially faster and
lower-memory than JVM Clojure source loading and Cream source loading, but it
does not currently approach Babashka, let-go, or Go startup cost. Jolt remains
suitable when a self-contained Chez-based binary or Jolt execution itself is
the requirement; a resident process is preferable when repeated Jolt
invocations must have low latency.
