# mdd2

A small Jolt CLI application that validates every fenced `d2` code block in a
Markdown document using [D2](https://d2lang.com/)'s `--check` mode.

## Requirements

- [Jolt](https://jolt-lang.net/) on `PATH` (or invoke the repository launcher)
- the `d2` CLI on `PATH`

## Usage

Validate the repository example document:

```sh
jolt mdd2.clj
```

Validate a specific Markdown file:

```sh
jolt mdd2.clj path/to/document.md
```

The command prints a success summary and exits with status `0` when all D2
blocks are valid. For invalid diagrams it reports the Markdown fence line and
D2's diagnostic on stderr, then exits with status `1`. Passing more than one
file exits with status `2`.
