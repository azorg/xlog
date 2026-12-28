#!/usr/bin/env python3
"""Проверить версию и свежесть информативных документов xlog."""

import hashlib
from pathlib import Path
import re
import subprocess
import sys


def main():
    root = Path(__file__).resolve().parents[1]
    version = (root / "VERSION.txt").read_text(encoding="utf-8").strip()
    if not version:
        raise ValueError("VERSION.txt is empty")
    doc_go_digest = hashlib.sha256((root / "doc.go").read_bytes()).hexdigest()
    for name in ("IDEA", "FEATURES"):
        source = (root / f"{name}.md").read_bytes()
        text = source.decode("utf-8")
        if name == "IDEA":
            stamps = re.findall(r"^<!-- doc-go-sha256: ([a-f0-9]{64}) -->$", text, re.M)
            if stamps != [doc_go_digest]:
                raise ValueError("doc.go changed: review IDEA.md §3.3 and update doc-go-sha256")
        rows = re.findall(r"^\| Версия xlog \| ([^|]+) \|$", text, re.M)
        if rows != [version]:
            raise ValueError(f"{name}.md: expected xlog version {version}")
        cover = subprocess.check_output(
            ["pdftotext", "-f", "1", "-l", "1", "-layout", root / f"{name}.pdf", "-"],
            encoding="utf-8",
        )
        # Вёрстка помещает значение под заголовком «Версия» в первой колонке.
        if not re.search(rf"^\s*Версия[^\n]*\n[ \t]*{re.escape(version)}(?:[ \t]{{2,}}|[ \t]*$)", cover, re.M):
            raise ValueError(f"{name}.pdf: cover must show xlog version {version}")
        marker = f"{name}-SHA256:{hashlib.sha256(source).hexdigest()}"
        if marker not in "".join(cover.split()):
            raise ValueError(f"{name}.pdf: fingerprint does not match {name}.md")
    print(f"presentation-check: IDEA and FEATURES match xlog {version}")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        sys.exit(f"presentation-check: {exc}")
