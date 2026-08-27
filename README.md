# mdd2

A Jolt command-line application that uses
[markdown-clj](https://github.com/yogthos/markdown-clj) to locate rendered D2
code fences in a Markdown document and validates every diagram with
[D2](https://d2lang.com/)'s `--check` mode. Its CLI is scaffolded with
[babashka/cli](https://github.com/babashka/cli).

## Requirements

- [Jolt](https://jolt-lang.net/) on `PATH`
- the `d2` CLI on `PATH`

`deps.edn` pins `markdown-clj` and `babashka/cli` by Git SHA. The included
`clj-yaml` shim satisfies markdown-clj's optional YAML-front-matter dependency;
YAML front matter is not used.

## Usage

Show help:

```sh
JOLT_FEATURES=clj,jolt,default jolt -M:run
# or
JOLT_FEATURES=clj,jolt,default jolt -M:run --help
```

Validate a Markdown document:

```sh
JOLT_FEATURES=clj,jolt,default jolt -M:run path/to/document.md
```

`<markdown-file>` is required. The command prints help when invoked without
arguments, and babashka/cli provides `--help` and `-h` support. It exits with
status `0` when all D2 blocks are valid, `1` for invalid diagrams or CLI input,
and reports each invalid diagram’s Markdown fence line and D2 diagnostic on
stderr.
