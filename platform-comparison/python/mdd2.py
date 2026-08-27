#!/usr/bin/env python3
"""Validate every fenced D2 code block in a Markdown document."""

import argparse
import html
import re
import subprocess
import sys
from pathlib import Path


def d2_blocks(markdown: str):
    """Return each D2 fenced block and its opening source line."""
    pattern = re.compile(r"^\s*```d2(?:\s+.*)?\n(.*?)^\s*```\s*$", re.MULTILINE | re.DOTALL)
    for match in pattern.finditer(markdown):
        yield markdown.count("\n", 0, match.start()) + 1, html.unescape(match.group(1))


def validate(path: Path) -> int:
    failures = []
    for line, source in d2_blocks(path.read_text()):
        result = subprocess.run(["d2", "--check", "-"], input=source, text=True,
                                stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
        if result.returncode:
            failures.append((line, result.stderr))
    if not failures:
        print(f"Validated {sum(1 for _ in d2_blocks(path.read_text()))} D2 code block(s) in {path}")
        return 0
    for line, diagnostic in failures:
        print(f"{path}:{line}: D2 validation failed", file=sys.stderr)
        print(diagnostic, end="" if diagnostic.endswith("\n") else "\n", file=sys.stderr)
    return 1


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate every fenced d2 code block in a Markdown document.")
    parser.add_argument("file", type=Path, metavar="markdown-file", nargs="?",
                        help="Markdown document whose D2 code fences will be validated.")
    args = parser.parse_args()
    if args.file is None:
        parser.print_help()
        return 0
    return validate(args.file)


if __name__ == "__main__":
    raise SystemExit(main())
