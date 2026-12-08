#!/usr/bin/env python3
"""Check that the development ledger, not the deployment, is complete."""
import argparse
from pathlib import Path
import re
import sys


def count_sprints(text: str, expected: int | None = None) -> int:
    rows = []
    for line in text.splitlines():
        if not re.match(r"^\|\s*\d", line):
            continue
        row = re.fullmatch(r"\|\s*(\d+)\s*\|\s*(.*?)\s*\|\s*", line)
        if not row or not row[2].strip():
            raise ValueError(f"unreadable or empty sprint row near entry {len(rows) + 1}")
        number = int(row[1])
        if number != len(rows) + 1:
            raise ValueError(f"expected sprint {len(rows) + 1}, found {number}")
        rows.append(number)
    if not 1 <= len(rows) <= 100:
        raise ValueError("the ledger must contain between 1 and 100 sprint rows")
    if expected is not None and len(rows) != expected:
        raise ValueError(f"expected {expected} sprint rows, found {len(rows)}")
    return len(rows)


def self_test() -> None:
    def rejects(text: str, expected: int | None = None) -> None:
        try:
            count_sprints(text, expected)
        except ValueError:
            return
        raise RuntimeError("invalid sprint ledger passed")

    valid = "".join(f"| {i} | verified change {i} |\n" for i in range(1, 101))
    if count_sprints(valid, 100) != 100:
        raise RuntimeError("valid sprint ledger failed")
    rejects(valid.replace("| 43 | verified change 43 |\n", ""))
    rejects(valid.replace("| 43 |", "| 42 |"))
    rejects(valid.replace("| 43 | verified change 43 |", "| 43 | |"))
    rejects("| 2 | previous |\n| 1 | later |")
    rejects("| 1 | valid development |", 100)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expected", type=int)
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()
    ledger = Path(__file__).resolve().parents[1] / "docs/development/100-sprint-run.md"
    try:
        if args.self_test:
            self_test()
        count = count_sprints(ledger.read_text(encoding="utf-8"), args.expected)
    except (OSError, ValueError, RuntimeError) as exc:
        sys.exit(f"FAIL sprint ledger: {exc}")
    print(f"PASS sprint ledger: {count} consecutive documented entries; not live evidence")
