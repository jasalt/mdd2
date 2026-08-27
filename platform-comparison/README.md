# Reference implementations

Each subdirectory holds a standalone reference implementation of the Markdown
D2 validator used by [`PLATFORM-COMPARISON.md`](PLATFORM-COMPARISON.md).
They all print help with no arguments, accept one Markdown file, and validate
its fenced `d2` blocks. Most invoke the external `d2` command; exceptions are
documented in their subdirectories.

| Directory | Runtime | Run | Build standalone binary |
| --- | --- | --- | --- |
| `python/` | Python 3 | `python3 mdd2.py [FILE]` | n/a |
| `jolt/` | Jolt | `jolt -M:run [FILE]` | `jolt build -m mdd2 -o mdd2` |
| `go/` | Go (minimal subprocess baseline) | `go run . [FILE]` | `go build -trimpath -ldflags='-s -w' -o mdd2 .` |
| `glj/` | Glojure + gomarkdown | `./mdd2-glj mdd2.glj [FILE]` | `go build -trimpath -ldflags='-s -w' -o mdd2-glj ./cmd/glj` |
| `babashka/` | Babashka | `bb mdd2.clj [FILE]` | n/a |
| `clojure/` | JVM Clojure | `clojure -M:run [FILE]` | n/a |
| `cream/` | Cream | `cream -Scp . -M -m mdd2 [FILE]` | Cream source-loading comparison |
| `let-go/` | let-go | `let-go mdd2.lg [FILE]` | `let-go -b mdd2 mdd2.lg` |

Run these commands from the relevant platform directory. The primary native Go
validator now lives at the repository root; `go/` remains the original minimal
Go subprocess baseline measured by the comparison. `glj/` builds a custom
Glojure launcher with generated interop bindings for `gomarkdown`; see its
README for regeneration and benchmark commands. `clojure/` resolves
`babashka/cli` from its pinned Git dependency. Cream is experimental and needs
its binary installed separately. The let-go implementation uses a temporary D2
file because let-go's `os/sh` API does not provide subprocess stdin.
