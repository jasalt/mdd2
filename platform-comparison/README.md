# Platform comparison reference implementations

Each `platform-comparison/` subdirectory holds a standalone reference implementation of the Markdown
D2 validator used by [`PLATFORM-COMPARISON.md`](PLATFORM-COMPARISON.md).
They all print help with no arguments, accept one Markdown file, and validate
its fenced `d2` blocks. Most invoke the external `d2` command; exceptions are
documented in their subdirectories.
