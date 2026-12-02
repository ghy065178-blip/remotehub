#!/usr/bin/env python3
"""Verify upstream manifest pins, license files, cached checkouts, and compose pins."""

from __future__ import annotations

import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MANIFEST_PATH = ROOT / "upstream" / "manifest.json"
CACHE_DIR = ROOT / ".cache" / "upstream-src"
COMPOSE_PATH = ROOT / "infra" / "rustdesk-server" / "docker-compose.yml"

REQUIRED_FIELDS = (
    "name",
    "repo",
    "role",
    "tag",
    "commit",
    "license_spdx",
    "license_file",
    "build_deps",
    "platforms",
    "local_patches",
)
FORBIDDEN_TAGS = {"latest", "main", "master", "nightly"}
COMMIT_RE = re.compile(r"^[0-9a-f]{40}$")


def main() -> int:
    failures: list[str] = []

    if not MANIFEST_PATH.is_file():
        print(f"missing manifest: {MANIFEST_PATH}", file=sys.stderr)
        return 1

    try:
        entries = json.loads(MANIFEST_PATH.read_text(encoding="utf-8"))
    except json.JSONDecodeError as exc:
        print(f"invalid manifest JSON: {exc}", file=sys.stderr)
        return 1

    if not isinstance(entries, list) or not entries:
        print("manifest must be a non-empty JSON array", file=sys.stderr)
        return 1

    seen_names: set[str] = set()
    for idx, entry in enumerate(entries):
        if not isinstance(entry, dict):
            failures.append(f"entry[{idx}] must be an object")
            continue

        for field in REQUIRED_FIELDS:
            if field not in entry:
                failures.append(f"entry[{idx}] missing field {field!r}")

        name = str(entry.get("name", f"entry[{idx}]"))
        if name in seen_names:
            failures.append(f"duplicate upstream name: {name}")
        seen_names.add(name)

        tag = str(entry.get("tag", ""))
        if not tag or tag.lower() in FORBIDDEN_TAGS or "nightly" in tag.lower():
            failures.append(f"{name}: invalid or floating tag {tag!r}")

        commit = str(entry.get("commit", ""))
        if not COMMIT_RE.match(commit):
            failures.append(f"{name}: commit {commit!r} is not a 40-char lowercase hex SHA")

        license_rel = str(entry.get("license_file", ""))
        license_path = ROOT / license_rel
        if not license_rel or not license_path.is_file() or license_path.stat().st_size == 0:
            failures.append(f"{name}: missing or empty license file {license_rel!r}")

        cached = CACHE_DIR / name
        if cached.exists():
            proc = subprocess.run(
                ["git", "-C", str(cached), "rev-parse", "HEAD"],
                text=True,
                capture_output=True,
            )
            if proc.returncode != 0:
                failures.append(f"{name}: failed to read HEAD in {cached}: {proc.stderr.strip()}")
            else:
                head = proc.stdout.strip()
                if head != commit:
                    failures.append(
                        f"{name}: cached HEAD {head} != manifest commit {commit}"
                    )

    if COMPOSE_PATH.is_file():
        compose_text = COMPOSE_PATH.read_text(encoding="utf-8")
        if ":latest" in compose_text:
            failures.append(f"{COMPOSE_PATH.relative_to(ROOT)} must not reference ':latest'")

    if failures:
        print("upstream version checks failed", file=sys.stderr)
        for item in failures:
            print(f"- {item}", file=sys.stderr)
        return 1

    print(f"upstream version checks passed ({len(entries)} entries)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
