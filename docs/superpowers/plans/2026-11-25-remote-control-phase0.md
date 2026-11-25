# Remote Control Phase 0 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver a documented, testable Phase 0 foundation for the cross-platform remote-control project without claiming that any platform capture, encoding, input injection, or remote session is implemented.

**Architecture:** A small dependency-free C++20 protocol library owns typed input events, JSON wire encoding/decoding, validation, and session-state transitions. A standard-library Go signaling service exposes only health and version endpoints for the Phase 0 build gate. Documentation freezes product scope, protocol, security, performance vocabulary, platform evidence fields, and decision defaults. GitHub Actions runs documentation validation, C++ tests, and Go tests/builds on Linux, macOS, and Windows runners.

**Tech Stack:** C++20, CMake 3.20+, Make, Go 1.22+, Python 3, GitHub Actions.

---

## Task 1: Freeze the repository baseline and project documentation

**Files:**
- Create: `.gitignore`
- Create: `README.md`
- Create: `docs/roadmap.md` by copying the supplied planning report
- Create: `docs/requirements.md`
- Create: `docs/architecture.md`
- Create: `docs/platform-matrix.md`
- Create: `docs/security.md`
- Create: `docs/performance.md`
- Create: `docs/testing.md`
- Create: `docs/decision-log.md`
- Create: `docs/STATUS.md`

- [ ] **Step 1: Copy the supplied roadmap into the repository**

Run:

```bash
cp "/Users/ghy/Documents/Codex/2026-11-25/new-chat-3/outputs/2026-11-25-跨平台远程控制软件开发规划路线报告.md" docs/roadmap.md
```

Expected: `docs/roadmap.md` exists and contains the Phase 0–8 roadmap, the explicit platform boundaries, and the execution rule that only one phase advances at a time.

- [ ] **Step 2: Write the product boundary documents**

`docs/requirements.md` must state that the MVP covers authorized Windows and macOS desktop endpoints, staged Android endpoint support, iOS/iPadOS as a control endpoint with limited in-app interaction evaluation, screen/audio/input/clipboard/file/session features, and explicit user confirmation for every remote-control session. It must list iOS system-level control, jailbreak/root, DRM bypass, unattended access, and unverified platform capabilities as out of scope for Phase 0.

`docs/architecture.md` must describe the control, media, input/data, and diagnostics planes and the `core`, `agent`, `clients`, `server`, `infra`, `tests`, and `tools` directory responsibilities. It must state that WebRTC, DTLS-SRTP, and two DataChannels are the first transport choice and that Phase 0 does not implement a media pipeline.

`docs/platform-matrix.md` must contain one row for Windows, macOS, Android, and iOS/iPadOS with columns for role, capture API, input API, permission state, minimum-version field, test-device field, evidence status, and current limitations. Every evidence status must be `not tested` in Phase 0.

`docs/security.md` must state independent device identity keys, one-time pairing codes, target confirmation, per-session capability tokens, replay checks, immediate input stop on revocation or permission loss, separate file-transfer authorization, and minimum audit fields.

`docs/performance.md` must define 30 Mbps, the 144 Hz acceptance preconditions, and the required metrics `capture_fps`, `encode_fps`, `send_fps`, `receive_fps`, `decode_fps`, `present_fps`, `bitrate_bps`, `packet_loss_rate`, `rtt_ms`, `encode_queue_ms`, `decode_queue_ms`, `input_to_present_ms`, `reconnect_count`, and `relay_bytes`.

`docs/testing.md` must separate unit, integration, platform, weak-network, performance, and evidence-recording checks. It must explicitly say that Phase 0 runs only documentation, protocol, and signaling-service checks.

- [ ] **Step 3: Record the frozen decisions**

`docs/decision-log.md` must record these decisions with date, rationale, and consequence.

```text
30M = 30 Mbps.
Initial product priority = remote office and operations, with high-refresh performance measured later.
Every remote-control session requires target confirmation. Unattended access is deferred.
The first device matrix and minimum OS versions are fields to fill after hardware is available.
iOS controlled-endpoint Phase 1 capability is limited to screen sharing, viewing, and limited in-app interaction evaluation.
Phase 0 uses a single-region test service shape and does not deploy production infrastructure.
H.264 is the initial codec. HEVC and AV1 are capability-detected later.
```

- [ ] **Step 4: Write the README and status file**

`README.md` must include project purpose, current phase, a quick local verification command, the CI command set, the current non-goals, the planned phase sequence, and a warning that Phase 0 is not a usable remote-control product yet. It must link to `docs/roadmap.md`, `docs/requirements.md`, `docs/protocol.md`, `docs/security.md`, `docs/platform-matrix.md`, `docs/testing.md`, and `docs/STATUS.md`.

`docs/STATUS.md` must use this exact structure and initially describe the work as in progress.

```markdown
# 当前开发状态

## 当前阶段
Phase 0

## 已完成
- 设计规范与实现计划已提交

## 验证命令
待实现后填写

## 验证结果
待实现后填写

## 已知限制
- 尚未实现平台采集、编码、解码、输入注入、账号、TURN 或用户界面

## 下一步
- 完成协议核心库、信令服务骨架和 CI
```

- [ ] **Step 5: Validate document scope before coding**

Run:

```bash
rg -n "Phase 0|not tested|30 Mbps|target confirmation|not implement|iOS" docs README.md
```

Expected: the required scope and limitations are present, and no document calls Phase 0 a completed remote-control implementation.

- [ ] **Step 6: Commit the documentation baseline**

```bash
git add .gitignore README.md docs/roadmap.md docs/requirements.md docs/architecture.md docs/platform-matrix.md docs/security.md docs/performance.md docs/testing.md docs/decision-log.md docs/STATUS.md
git commit -m "docs: freeze phase 0 requirements and boundaries"
```

## Task 2: Implement the dependency-free C++20 protocol core

**Files:**
- Create: `core/protocol/include/remote_control/protocol.hpp`
- Create: `core/protocol/src/protocol.cpp`
- Create: `tests/unit/protocol_tests.cpp`
- Create: `CMakeLists.txt`
- Create: `Makefile`

- [ ] **Step 1: Write the failing protocol tests**

`tests/unit/protocol_tests.cpp` must exercise the public API with these cases.

```cpp
int main() {
  using namespace remote_control::protocol;
  InputEvent event = valid_pointer_event();
  const std::string encoded = encode_input_event(event);
  const auto decoded = decode_input_event(encoded);
  require(decoded.has_value(), "valid event decodes");
  require(decoded->session_id == event.session_id, "session id round trips");
  require(decoded->sequence == event.sequence, "sequence round trips");
  require(decoded->normalized_x == event.normalized_x, "x coordinate round trips");
  require(validate_input_event(event, 1000).has_value() == false, "valid event validates");
  InputEvent future = event;
  future.timestamp_monotonic_ms = 2501;
  require(validate_input_event(future, 1000).has_value(), "future timestamp is rejected");
  require(validate_input_event(event, 1000).has_value() == false, "valid timestamp remains valid");
  require(!decode_input_event("{}"), "missing fields are rejected");

  require(can_transition(SessionState::New, SessionState::Pairing), "new enters pairing");
  require(!can_transition(SessionState::New, SessionState::Active), "new cannot skip confirmation");
  require(can_transition(SessionState::AwaitingTargetConfirmation, SessionState::Active), "confirmation activates session");
  require(!can_transition(SessionState::Ended, SessionState::Active), "ended session cannot reactivate");
}
```

The test helper must fail with a non-zero exit code and print the case name on failure. `valid_pointer_event()` must populate every field, including session ID, sequence, monotonic timestamp, display ID, normalized coordinates, pointer ID, modifiers, orientation, and capability token.

- [ ] **Step 2: Run the tests to verify they fail**

Run:

```bash
make test
```

Expected: FAIL because the protocol header, implementation, and build target do not exist yet.

- [ ] **Step 3: Add the public protocol types**

`protocol.hpp` must define these public types without third-party dependencies.

```cpp
enum class EventType { PointerMove, PointerButton, Wheel, KeyDown, KeyUp, TouchStart, TouchMove, TouchEnd };
enum class Orientation { Deg0, Deg90, Deg180, Deg270 };
enum class SessionState { New, Pairing, AwaitingTargetConfirmation, Active, Ending, Ended };

struct InputEvent {
  std::string session_id;
  std::uint64_t sequence;
  std::uint64_t timestamp_monotonic_ms;
  std::string display_id;
  EventType event_type;
  double normalized_x;
  double normalized_y;
  std::uint32_t pointer_id;
  std::int32_t button_or_key_code;
  std::uint32_t modifiers;
  Orientation orientation;
  std::string capability_token;
};

std::string encode_input_event(const InputEvent& event);
std::optional<InputEvent> decode_input_event(std::string_view json);
std::optional<std::string> validate_input_event(const InputEvent& event, std::uint64_t now_ms);
bool can_transition(SessionState from, SessionState to);
```

Validation must reject an empty session ID, empty display ID, empty capability token, sequence zero, timestamps more than 1000 ms in the future, coordinates outside `[0.0, 1.0]`, and an unknown enum value. The validator returns `std::nullopt` for a valid event and a stable machine-readable error string otherwise.

- [ ] **Step 4: Implement canonical JSON encoding and bounded decoding**

`protocol.cpp` must encode fields in a fixed order as a single JSON object with string, integer, and floating-point values. Implement only the parser needed for the declared fields. It must reject missing fields, malformed delimiters, duplicate fields, trailing non-whitespace data, and values that cannot be represented by the declared type. Escape `\\`, `"`, and control characters when encoding strings. The parser must not accept unknown event or orientation names.

The implementation must keep `can_transition` explicit. Valid transitions are `New → Pairing`, `Pairing → AwaitingTargetConfirmation`, `AwaitingTargetConfirmation → Active`, `Active → Ending`, and `Ending → Ended`. No other transition is valid.

- [ ] **Step 5: Add CMake and Make build entry points**

`CMakeLists.txt` must build a `remote_control_protocol` library, a `remote_control_protocol_tests` executable, and a CTest entry named `protocol_tests` using C++20 and warnings. `Makefile` must provide `test`, `docs`, `server-test`, and `ci` targets. `test` must compile with `$(CXX) -std=c++20 -Wall -Wextra -Wpedantic` and run the executable. `docs` must run `python3 scripts/validate_docs.py`. `server-test` must fail with a clear message when `go` is not installed and otherwise run `cd server/signaling && go test ./...`. `ci` must run `docs`, `test`, and `server-test` in order.

- [ ] **Step 6: Run the tests to verify they pass**

Run:

```bash
make test
```

Expected: the C++ protocol test executable exits with code 0 and reports all cases passed.

- [ ] **Step 7: Commit the protocol core**

```bash
git add CMakeLists.txt Makefile core/protocol tests/unit/protocol_tests.cpp
git commit -m "feat: add phase 0 protocol core"
```

## Task 3: Add the minimal Go signaling service

**Files:**
- Create: `server/signaling/go.mod`
- Create: `server/signaling/main.go`
- Create: `server/signaling/main_test.go`

- [ ] **Step 1: Write the failing service tests**

`main_test.go` must use `net/http/httptest` to assert the following behavior.

```go
func TestHealthEndpoint(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/health", nil)
    response := httptest.NewRecorder()
    newHandler("phase0-dev").ServeHTTP(response, request)
    if response.Code != http.StatusOK || response.Body.String() != "ok\\n" {
        t.Fatalf("unexpected health response: %d %q", response.Code, response.Body.String())
    }
}

func TestVersionEndpoint(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/version", nil)
    response := httptest.NewRecorder()
    newHandler("phase0-dev").ServeHTTP(response, request)
    if response.Code != http.StatusOK || response.Body.String() != "phase0-dev\\n" {
        t.Fatalf("unexpected version response: %d %q", response.Code, response.Body.String())
    }
}

func TestUnknownEndpoint(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/sessions", nil)
    response := httptest.NewRecorder()
    newHandler("phase0-dev").ServeHTTP(response, request)
    if response.Code != http.StatusNotFound {
        t.Fatalf("unexpected status: %d", response.Code)
    }
}
```

- [ ] **Step 2: Run the service tests to verify they fail**

Run:

```bash
cd server/signaling && go test ./...
```

Expected: FAIL until the module and handler exist. If the local machine still has no Go toolchain, record the missing executable and run this step in CI after the repository is pushed.

- [ ] **Step 3: Implement the service**

`go.mod` must declare `module remote-control/server/signaling` and `go 1.22`.

`main.go` must define `newHandler(version string) http.Handler`, serve `GET /health` with `ok\\n`, serve `GET /version` with the configured version followed by a newline, return 404 for all other paths, and start an HTTP server on `:${PORT}` with `PORT=8080` by default. The service must not claim to implement authentication, signaling, ICE, or media transport. Keep all code in the standard library.

- [ ] **Step 4: Run the service tests and build**

Run:

```bash
cd server/signaling && gofmt -w . && go test ./... && go build ./...
```

Expected: formatting, tests, and build all exit 0.

- [ ] **Step 5: Commit the signaling skeleton**

```bash
git add server/signaling
git commit -m "feat: add phase 0 signaling service skeleton"
```

## Task 4: Add documentation validation and CI

**Files:**
- Create: `scripts/validate_docs.py`
- Create: `.github/workflows/ci.yml`

- [ ] **Step 1: Write the documentation validator test cases**

The validator must check that these files exist: `README.md`, `docs/roadmap.md`, `docs/requirements.md`, `docs/architecture.md`, `docs/protocol.md`, `docs/platform-matrix.md`, `docs/security.md`, `docs/performance.md`, `docs/testing.md`, `docs/decision-log.md`, and `docs/STATUS.md`. It must check that `docs/protocol.md` contains a version, message direction, field types, sequence rules, and error codes, and that `docs/STATUS.md` contains `Phase 0`, `验证命令`, `验证结果`, `已知限制`, and `下一步`.

- [ ] **Step 2: Run the validator to verify it fails**

Run:

```bash
python3 scripts/validate_docs.py
```

Expected: FAIL with a list of missing files or required markers until the documentation and protocol files are complete.

- [ ] **Step 3: Implement the validator**

Use only Python 3 standard-library modules. Resolve the repository root from `Path(__file__).resolve().parents[1]`, collect all failures, print one line per failure, and exit 1 when any failure exists. Print `documentation checks passed` and exit 0 when all checks pass. Do not silently skip missing files.

- [ ] **Step 4: Add the GitHub Actions workflow**

`.github/workflows/ci.yml` must run on pushes and pull requests with a matrix of `ubuntu-latest`, `macos-latest`, and `windows-latest`. Each job must check out the repository, set up Python 3, set up Go 1.22, run `python3 scripts/validate_docs.py` or the Windows equivalent, configure and build the CMake project in `build`, run `ctest --test-dir build --output-on-failure`, run `gofmt -l` and fail if it prints any file, then run `go test ./...` and `go build ./...` inside `server/signaling`. The workflow must not claim platform-device or remote-control acceptance.

- [ ] **Step 5: Run local checks available on this machine**

Run:

```bash
python3 scripts/validate_docs.py
make test
```

Expected: both commands exit 0. Run `make server-test` and record the explicit missing-Go result if Go is still unavailable locally. The CI workflow remains the authoritative cross-platform build check.

- [ ] **Step 6: Commit CI and validation**

```bash
git add scripts/validate_docs.py .github/workflows/ci.yml
git commit -m "ci: validate phase 0 across platforms"
```

## Task 5: Complete protocol documentation and update status

**Files:**
- Create: `docs/protocol.md`
- Modify: `docs/STATUS.md`
- Modify: `README.md` if command paths or limitations changed

- [ ] **Step 1: Document the protocol from the implemented public API**

`docs/protocol.md` must include protocol version `0.1`, message directions `controller → agent`, `agent → controller`, and `server ↔ endpoint`, the reliable and low-latency DataChannel roles, a typed field table for `InputEvent`, the JSON example emitted by the C++ library, the five valid session transitions, the sequence and timestamp rules, and an error-code table containing at least `invalid_message`, `invalid_session`, `invalid_sequence`, `expired_timestamp`, `missing_capability`, `invalid_state`, `permission_denied`, and `internal_error`.

- [ ] **Step 2: Run the documentation validator and protocol tests**

Run:

```bash
python3 scripts/validate_docs.py
make test
```

Expected: both commands exit 0.

- [ ] **Step 3: Record actual verification evidence**

Update `docs/STATUS.md` with the exact commands run, the C++ test result, the documentation validator result, the Go result from local or CI evidence, the current commit, and the known limitation that no real device, media path, permission flow, or network session has been tested. Set the next step to Phase 1 only after the Phase 0 acceptance checklist below is satisfied.

- [ ] **Step 4: Commit the completed Phase 0 evidence**

```bash
git add docs/protocol.md docs/STATUS.md README.md
git commit -m "docs: record phase 0 verification evidence"
```

## Task 6: Perform the Phase 0 project review

**Files:**
- Review: all tracked files
- Modify: only files with a finding tied to a Phase 0 requirement

- [ ] **Step 1: Check the requirements line by line**

Run:

```bash
git status --short
git log --oneline --decorate -5
rg -n "TODO|TBD|placeholder|not tested|Phase 1|Phase 0" README.md docs core server tests scripts .github
```

Review that every Phase 0 checklist item in `docs/roadmap.md` maps to a committed file or an explicit verified limitation. Reject any text that describes future platform functionality as already implemented.

- [ ] **Step 2: Run all available verification commands**

Run:

```bash
python3 scripts/validate_docs.py
make test
make ci
```

If `make ci` stops at `server-test` because Go is unavailable, run the C++ and docs portions locally and use the GitHub Actions run for the Go evidence. Do not mark the phase fully passed until the CI run is green.

- [ ] **Step 3: Verify the CMake path where a CMake toolchain is available**

Run:

```bash
cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
cmake --build build --parallel
ctest --test-dir build --output-on-failure
```

Expected: configure, build, and test all exit 0 on the CI runners. The local machine may lack CMake, which must remain documented as an environment limitation.

- [ ] **Step 4: Update `docs/STATUS.md` with the review result**

Record the final Phase 0 checklist, exact local commands, CI workflow URL or run identifier after push, and the Phase 1 entry condition. Keep the status factual and do not claim the remote-control product is usable before a later phase.

## Task 7: Publish the verified repository to GitHub

**Files:**
- No new source files. Git remote and publication metadata are updated only after review and green CI.

- [ ] **Step 1: Confirm the destination repository and visibility**

Inspect the connected GitHub account and existing repositories. If no destination is already specified, use a new repository named `remote-control` with private visibility unless the user selects another destination. Store the exact clone URL returned by the connected GitHub account as `REMOTE_URL`. Do not push before the destination is known.

- [ ] **Step 2: Push the reviewed main branch**

```bash
git remote add origin "$REMOTE_URL"
git push -u origin main
```

Use the connected GitHub integration or authenticated Git remote. Never place credentials in the remote URL or committed files.

- [ ] **Step 3: Wait for and inspect CI**

Confirm the pushed commit starts the workflow, inspect every matrix job, and fix any failure before declaring the Phase 0 publication complete. A green local C++ test without a green cross-platform CI run is insufficient.

- [ ] **Step 4: Make the final publication commit if status evidence changed**

```bash
git add docs/STATUS.md
git commit -m "docs: record phase 0 publication and CI review"
git push
```

Expected: GitHub contains the reviewed `main` branch, a README, the Phase 0 documentation, the protocol tests, the signaling skeleton, and a green CI run. The final report must list implemented files, verification evidence, limitations, and the exact Phase 1 entry condition.

