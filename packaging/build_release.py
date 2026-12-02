#!/usr/bin/env python3
"""Build cross-platform RemoteHub release packages (macOS .app/.dmg/.zip, Windows .zip, Linux server .tar.gz)."""

from __future__ import annotations

import argparse
import hashlib
import os
import platform
import shutil
import stat
import subprocess
import sys
import tarfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"
PACKAGING = ROOT / "packaging"
LICENSES_SRC = ROOT / "upstream" / "licenses"


def go_env(goos: str, goarch: str) -> dict[str, str]:
    env = os.environ.copy()
    env.update(
        {
            "CGO_ENABLED": "0",
            "GOOS": goos,
            "GOARCH": goarch,
            "GOCACHE": str(ROOT / ".cache" / "go-build"),
            "GOMODCACHE": str(ROOT / ".cache" / "go-mod"),
            "GOPATH": str(ROOT / ".cache" / "gopath"),
            "GOTOOLCHAIN": "local",
            "GOFLAGS": "-mod=mod",
        }
    )
    return env


def go_build(pkg: str, out_path: Path, goos: str, goarch: str) -> None:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    cmd = ["go", "build", "-trimpath", "-o", str(out_path), pkg]
    print(f"[build] {goos}/{goarch} {pkg} -> {out_path.relative_to(ROOT)}")
    subprocess.run(cmd, cwd=str(ROOT), env=go_env(goos, goarch), check=True)


def copy_licenses(dest_dir: Path) -> None:
    lic_dest = dest_dir / "licenses"
    if lic_dest.exists():
        shutil.rmtree(lic_dest)
    shutil.copytree(LICENSES_SRC, lic_dest)
    shutil.copy2(ROOT / "NOTICE.md", dest_dir / "NOTICE.md")
    shutil.copy2(PACKAGING / "common" / "UPSTREAM_SETUP.md", dest_dir / "UPSTREAM_SETUP.md")
    shutil.copy2(PACKAGING / "common" / "agent.json.example", dest_dir / "agent.json.example")


def make_zip(src_dir: Path, zip_path: Path) -> None:
    if zip_path.exists():
        zip_path.unlink()
    with zipfile.ZipFile(zip_path, "w", compression=zipfile.ZIP_DEFLATED) as zf:
        for file_path in sorted(src_dir.rglob("*")):
            if file_path.is_dir():
                continue
            rel = file_path.relative_to(src_dir)
            info = zipfile.ZipInfo.from_file(file_path, arcname=str(rel))
            info.compress_type = zipfile.ZIP_DEFLATED
            # Preserve executable permissions in zip external attributes
            mode = file_path.stat().st_mode
            info.external_attr = (mode & 0xFFFF) << 16
            zf.writestr(info, file_path.read_bytes())


def make_targz(src_dir: Path, tar_path: Path) -> None:
    if tar_path.exists():
        tar_path.unlink()
    with tarfile.open(tar_path, "w:gz") as tf:
        for file_path in sorted(src_dir.rglob("*")):
            rel = file_path.relative_to(src_dir)
            tf.add(file_path, arcname=str(rel), recursive=False)


def create_macos_dmg(version: str, arch: str) -> Path:
    stage = DIST / f"staging-macos-{arch}"
    dmg_stage = DIST / f"dmg-stage-macos-{arch}"
    if dmg_stage.exists():
        shutil.rmtree(dmg_stage)
    shutil.copytree(stage, dmg_stage)
    apps_link = dmg_stage / "Applications"
    if not apps_link.exists():
        os.symlink("/Applications", apps_link)

    dmg_out = DIST / f"RemoteHub-{version}-macos-{arch}.dmg"
    if dmg_out.exists():
        dmg_out.unlink()
    print(f"[dmg] creating {dmg_out.relative_to(ROOT)}")
    subprocess.run(
        [
            "hdiutil",
            "create",
            "-volname",
            f"RemoteHub {version}",
            "-srcfolder",
            str(dmg_stage),
            "-ov",
            "-format",
            "UDZO",
            str(dmg_out),
        ],
        check=True,
    )
    shutil.rmtree(dmg_stage)
    return dmg_out


def build_macos(version: str, arch: str, build_dmg: bool) -> list[Path]:
    stage = DIST / f"staging-macos-{arch}"
    if stage.exists():
        shutil.rmtree(stage)
    app_dir = stage / "RemoteHub.app"
    macos_dir = app_dir / "Contents" / "MacOS"
    res_dir = app_dir / "Contents" / "Resources"
    macos_dir.mkdir(parents=True, exist_ok=True)
    res_dir.mkdir(parents=True, exist_ok=True)

    go_build("./cmd/hub-api", macos_dir / "hub-api", "darwin", arch)
    go_build("./cmd/remotehub-agent", macos_dir / "remotehub-agent", "darwin", arch)
    # Build native Go binary directly as CFBundleExecutable "RemoteHub" (avoids APFS case-insensitive collision with "remotehub")
    go_build("./cmd/remotehub", macos_dir / "RemoteHub", "darwin", arch)

    plist_tmpl = (PACKAGING / "macos" / "Info.plist.tmpl").read_text(encoding="utf-8")
    (app_dir / "Contents" / "Info.plist").write_text(
        plist_tmpl.replace("${VERSION}", version), encoding="utf-8"
    )

    copy_licenses(res_dir)
    copy_licenses(stage)
    install_sh = stage / "install-agent.sh"
    shutil.copy2(PACKAGING / "macos" / "install-agent.sh", install_sh)
    install_sh.chmod(install_sh.stat().st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)

    # Strip Finder/xattr detritus and ad-hoc sign the .app bundle on macOS
    if platform.system() == "Darwin":
        if shutil.which("xattr"):
            subprocess.run(["xattr", "-cr", str(app_dir)], check=False)
        if shutil.which("codesign"):
            subprocess.run(["codesign", "--force", "--deep", "--sign", "-", str(app_dir)], check=False)

    outputs: list[Path] = []
    zip_out = DIST / f"RemoteHub-{version}-macos-{arch}.zip"
    make_zip(stage, zip_out)
    outputs.append(zip_out)

    if build_dmg and platform.system() == "Darwin" and shutil.which("hdiutil"):
        outputs.append(create_macos_dmg(version, arch))

    return outputs


def build_windows(version: str, arch: str) -> list[Path]:
    stage = DIST / f"staging-windows-{arch}"
    if stage.exists():
        shutil.rmtree(stage)
    stage.mkdir(parents=True, exist_ok=True)

    go_build("./cmd/hub-api", stage / "hub-api.exe", "windows", arch)
    go_build("./cmd/remotehub-agent", stage / "remotehub-agent.exe", "windows", arch)
    go_build("./cmd/remotehub", stage / "remotehub.exe", "windows", arch)

    for fname in ("Start-RemoteHub.bat", "Stop-RemoteHub.bat", "install.ps1", "uninstall.ps1"):
        shutil.copy2(PACKAGING / "windows" / fname, stage / fname)
    copy_licenses(stage)

    zip_out = DIST / f"RemoteHub-{version}-windows-{arch}.zip"
    make_zip(stage, zip_out)
    return [zip_out]


def build_linux_server(version: str, arch: str) -> list[Path]:
    stage = DIST / f"staging-linux-{arch}"
    if stage.exists():
        shutil.rmtree(stage)
    stage.mkdir(parents=True, exist_ok=True)

    go_build("./cmd/hub-api", stage / "hub-api", "linux", arch)
    go_build("./cmd/remotehub-agent", stage / "remotehub-agent", "linux", arch)
    shutil.copytree(ROOT / "infra", stage / "infra")
    copy_licenses(stage)

    tar_out = DIST / f"RemoteHub-server-{version}-linux-{arch}.tar.gz"
    make_targz(stage, tar_out)
    return [tar_out]


def verify_license_compliance(artifacts: list[Path]) -> None:
    expected_licenses = sorted(p.parent.name for p in LICENSES_SRC.glob("*/LICENSE"))
    for art in artifacts:
        if art.suffix == ".zip":
            with zipfile.ZipFile(art, "r") as zf:
                names = set(zf.namelist())
                if "NOTICE.md" not in names:
                    raise RuntimeError(f"{art.name} missing NOTICE.md")
                for lic_name in expected_licenses:
                    if f"licenses/{lic_name}/LICENSE" not in names:
                        raise RuntimeError(f"{art.name} missing licenses/{lic_name}/LICENSE")
                if "macos" in art.name:
                    exe_info = zf.getinfo("RemoteHub.app/Contents/MacOS/RemoteHub")
                    if exe_info.file_size < 1_000_000:
                        raise RuntimeError(
                            f"{art.name}: RemoteHub executable unexpectedly small ({exe_info.file_size} bytes); expected compiled Mach-O binary"
                        )
        elif art.name.endswith(".tar.gz"):
            with tarfile.open(art, "r:gz") as tf:
                names = set(tf.getnames())
                if "NOTICE.md" not in names:
                    raise RuntimeError(f"{art.name} missing NOTICE.md")
                for lic_name in expected_licenses:
                    if f"licenses/{lic_name}/LICENSE" not in names:
                        raise RuntimeError(f"{art.name} missing licenses/{lic_name}/LICENSE")


def write_checksums(artifacts: list[Path]) -> Path:
    sums_path = DIST / "SHA256SUMS.txt"
    lines: list[str] = []
    for art in sorted(artifacts):
        h = hashlib.sha256(art.read_bytes()).hexdigest()
        lines.append(f"{h}  {art.name}")
    sums_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return sums_path


def main() -> int:
    parser = argparse.ArgumentParser(description="Build RemoteHub multi-platform release bundles.")
    parser.add_argument("--version", default="0.1.0", help="Release version string")
    parser.add_argument("--skip-dmg", action="store_true", help="Skip macOS DMG generation")
    parser.add_argument("--dmg-only", action="store_true", help="Only build macOS arm64 DMG from existing staging and refresh SHA256SUMS")
    args = parser.parse_args()

    DIST.mkdir(parents=True, exist_ok=True)
    if args.dmg_only:
        create_macos_dmg(args.version, "arm64")
        all_arts = [
            p for p in DIST.iterdir()
            if p.is_file() and (p.suffix in (".zip", ".dmg") or p.name.endswith(".tar.gz"))
        ]
        sums = write_checksums(all_arts)
        print(f"[dmg-only] updated {sums.relative_to(ROOT)} ({len(all_arts)} artifacts)")
        return 0

    artifacts: list[Path] = []

    artifacts.extend(build_macos(args.version, "arm64", build_dmg=not args.skip_dmg))
    artifacts.extend(build_macos(args.version, "amd64", build_dmg=False))
    artifacts.extend(build_windows(args.version, "amd64"))
    artifacts.extend(build_windows(args.version, "arm64"))
    artifacts.extend(build_linux_server(args.version, "amd64"))
    artifacts.extend(build_linux_server(args.version, "arm64"))

    verify_license_compliance(artifacts)
    sums = write_checksums(artifacts)

    print("\n=== Release artifacts verified ===")
    for art in sorted(artifacts):
        size_mb = art.stat().st_size / (1024 * 1024)
        print(f"  {art.relative_to(ROOT)} ({size_mb:.2f} MB)")
    print(f"  {sums.relative_to(ROOT)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
