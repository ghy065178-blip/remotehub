from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]

required_files = [
    "README.md",
    "docs/roadmap.md",
    "docs/requirements.md",
    "docs/architecture.md",
    "docs/protocol.md",
    "docs/platform-matrix.md",
    "docs/security.md",
    "docs/performance.md",
    "docs/testing.md",
    "docs/decision-log.md",
    "docs/STATUS.md",
    "docs/dual-stack-decision-log.md",
    "upstream/README.md",
    "docs/api/control-plane.md",
    "docs/adapters.md",
    "docs/data-model.md",
    "NOTICE.md",
]

required_markers = {
    "docs/protocol.md": [
        "Protocol version",
        "Message directions",
        "Field types",
        "Sequence rules",
        "Error codes",
    ],
    "docs/STATUS.md": [
        "Phase 0",
        "验证命令",
        "验证结果",
        "已知限制",
        "下一步",
    ],
    "docs/platform-matrix.md": [
        "Windows",
        "macOS",
        "Android",
        "iOS/iPadOS",
        "not tested",
    ],
}

failures = []

for relative_path in required_files:
    path = ROOT / relative_path
    if not path.is_file():
        failures.append(f"missing file: {relative_path}")

for relative_path, markers in required_markers.items():
    path = ROOT / relative_path
    if not path.is_file():
        continue
    content = path.read_text(encoding="utf-8")
    for marker in markers:
        if marker not in content:
            failures.append(f"missing marker {marker!r} in {relative_path}")

if failures:
    print("documentation checks failed")
    for failure in failures:
        print(f"- {failure}")
    sys.exit(1)

print("documentation checks passed")

