# Reference implementations

Each subdirectory holds a standalone reference implementation of the Markdown
D2 validator used by [`PLATFORM-COMPARISON.md`](PLATFORM-COMPARISON.md).
They all print help with no arguments, accept one Markdown file, and validate
its fenced `d2` blocks with the `d2` command.

| Directory | Runtime | Run | Build standalone binary |
| --- | --- | --- | --- |
| `python/` | Python 3 | `python3 mdd2.py [FILE]` | n/a |
| `go/` | Go | `go run . [FILE]` | `go build -trimpath -ldflags='-s -w' -o mdd2 .` |
| `babashka/` | Babashka | `bb mdd2.clj [FILE]` | n/a |
| `clojure/` | JVM Clojure | `clojure -M:run [FILE]` | n/a |
| `cream/` | Cream | `cream -Scp . -M -m mdd2 [FILE]` | Cream source-loading comparison |
| `let-go/` | let-go | `let-go mdd2.lg [FILE]` | `let-go -b mdd2 mdd2.lg` |

Run these commands from the relevant platform directory. `clojure/` resolves
`babashka/cli` from its pinned Git dependency. Cream is experimental and needs
its binary installed separately. The let-go implementation uses a temporary D2
file because let-go's `os/sh` API does not provide subprocess stdin.
