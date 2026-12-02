#!/usr/bin/env python3
"""Fetch pinned upstream repositories into .cache/upstream-src and extract licenses."""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MANIFEST_PATH = ROOT / "upstream" / "manifest.json"
CACHE_DIR = ROOT / ".cache" / "upstream-src"
LICENSE_CANDIDATES = (
    "LICENSE",
    "LICENCE",
    "LICENSE.md",
    "LICENCE.md",
    "LICENSE.txt",
    "LICENCE.txt",
    "COPYING",
    "COPYING.txt",
)


def run_git(args: list[str], cwd: Path | None = None) -> str:
    proc = subprocess.run(
        ["git", *args],
        cwd=str(cwd) if cwd else None,
        check=True,
        text=True,
        capture_output=True,
    )
    return proc.stdout.strip()


def find_license_file(repo_dir: Path) -> Path:
    for candidate in LICENSE_CANDIDATES:
        path = repo_dir / candidate
        if path.is_file():
            return path
    raise FileNotFoundError(f"no license file found in {repo_dir}")


def fetch_entry(entry: dict) -> None:
    name = entry["name"]
    repo = entry["repo"]
    tag = entry["tag"]
    expected_commit = entry["commit"]
    license_dest = ROOT / entry["license_file"]
    target_dir = CACHE_DIR / name

    CACHE_DIR.mkdir(parents=True, exist_ok=True)
    if not target_dir.exists():
        url = f"https://github.com/{repo}.git"
        if tag.startswith("commit-"):
            print(f"[fetch] fetching {repo}@{expected_commit[:12]} -> {target_dir}")
            target_dir.mkdir(parents=True, exist_ok=True)
            run_git(["init"], cwd=target_dir)
            run_git(["remote", "add", "origin", url], cwd=target_dir)
            run_git(["fetch", "--depth", "1", "origin", expected_commit], cwd=target_dir)
            run_git(["checkout", "FETCH_HEAD"], cwd=target_dir)
        else:
            print(f"[fetch] cloning {repo}@{tag} -> {target_dir}")
            run_git(["clone", "--depth", "1", "--branch", tag, url, str(target_dir)])
    else:
        print(f"[fetch] using existing {target_dir}")

    head_commit = run_git(["rev-parse", "HEAD"], cwd=target_dir)
    if head_commit != expected_commit:
        raise RuntimeError(
            f"{name}: HEAD {head_commit} does not match manifest commit {expected_commit}"
        )

    src_license = find_license_file(target_dir)
    license_dest.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(src_license, license_dest)
    print(f"[fetch] verified {name}@{tag} ({head_commit[:12]}), copied {src_license.name}")


def main() -> int:
    parser = argparse.ArgumentParser(description="Fetch pinned upstream repositories.")
    parser.add_argument("--name", help="Only fetch the specified upstream entry name")
    args = parser.parse_args()

    entries = json.loads(MANIFEST_PATH.read_text(encoding="utf-8"))
    if args.name:
        entries = [e for e in entries if e["name"] == args.name]
        if not entries:
            print(f"error: upstream {args.name!r} not found in manifest", file=sys.stderr)
            return 1

    for entry in entries:
        fetch_entry(entry)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
