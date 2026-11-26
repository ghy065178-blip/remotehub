# Remote Control Phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** Build the Windows LAN-loop foundation with device-independent core contracts, Windows capture/input adapters, a measurable local transport boundary, and tests that separate build evidence from real-device acceptance.

**Architecture:** Core C++ types describe captured frames, normalized input, metrics, and transport events without depending on Windows headers. Windows adapters are compiled only on Windows and call Desktop Duplication, Media Foundation H.264, and SendInput through narrow interfaces. Device-independent tests cover coordinate mapping, input ordering, frame metadata, and metric aggregation. A Windows CI job proves compilation, while the Phase 1 acceptance remains a two-device manual run.

**Tech Stack:** C++20, Windows SDK, Desktop Duplication API, Media Foundation, SendInput, CMake, GitHub Actions.

---

## Task 1: Define capture, input, metrics, and transport contracts

**Files:**
- Create: core/capture/include/remote_control/capture.hpp
- Create: core/input/include/remote_control/input.hpp
- Create: core/metrics/include/remote_control/metrics.hpp
- Create: core/transport/include/remote_control/transport.hpp
- Create: tests/unit/phase1_core_tests.cpp
- Modify: CMakeLists.txt

- [ ] Write failing tests for frame metadata, coordinate transforms, key-state ordering, and metric aggregation.
- [ ] Run the tests and confirm the missing headers fail the build.
- [ ] Implement dependency-free C++20 structs and pure functions.
- [ ] Compile and run the tests on macOS and Linux.
- [ ] Commit with feat: add phase 1 core contracts.

## Task 2: Implement the Windows capture adapter

**Files:**
- Create: agent/windows/capture/desktop_duplication_capture.hpp
- Create: agent/windows/capture/desktop_duplication_capture.cpp
- Create: agent/windows/capture/README.md
- Modify: CMakeLists.txt

- [ ] Define a Windows-only class that owns IDXGIOutputDuplication, acquires frames, reports width, height, refresh-rate field, monotonic timestamp, and dirty-region metadata.
- [ ] Handle DXGI_ERROR_ACCESS_LOST by releasing and recreating the duplication object.
- [ ] Release acquired frames on every success and failure path.
- [ ] Add a Windows-only compile target and a no-device construction test.
- [ ] Build the Windows target in GitHub Actions.
- [ ] Commit with feat: add windows desktop duplication adapter.

## Task 3: Implement Windows H.264 and input adapters

**Files:**
- Create: agent/windows/encoding/media_foundation_h264_encoder.hpp
- Create: agent/windows/encoding/media_foundation_h264_encoder.cpp
- Create: agent/windows/input/send_input_adapter.hpp
- Create: agent/windows/input/send_input_adapter.cpp
- Create: tests/platform/windows_input_mapping_tests.cpp
- Modify: CMakeLists.txt

- [ ] Define an encoder capability query that reports hardware or software fallback, profile, frame size, frame rate, and bitrate.
- [ ] Configure a low-latency Media Foundation H.264 transform with explicit output format.
- [ ] Map normalized coordinates through display bounds, scale, and orientation before creating MOUSEINPUT.
- [ ] Track pressed keys and release them on session end.
- [ ] Reject input until the target confirmation state is active.
- [ ] Build Windows targets and run mapping tests in CI.
- [ ] Commit with feat: add windows encoder and input adapters.

## Task 4: Add LAN transport and metrics integration boundaries

**Files:**
- Create: core/transport/src/lan_transport.cpp
- Create: agent/windows/session/windows_agent_session.hpp
- Create: agent/windows/session/windows_agent_session.cpp
- Create: clients/windows/session/windows_controller_session.hpp
- Create: clients/windows/session/windows_controller_session.cpp
- Create: tests/integration/phase1_session_tests.cpp
- Modify: CMakeLists.txt

- [ ] Define explicit frame and input packet headers with session ID, sequence, timestamp, payload type, and payload length.
- [ ] Reject malformed packet lengths, duplicate sequences, and input before confirmation.
- [ ] Connect capture, encoder, transport, input adapter, and metrics interfaces without hiding failures.
- [ ] Add an in-process loopback integration test for packet ordering and session transitions.
- [ ] Commit with feat: add phase 1 lan session boundary.

## Task 5: Add Windows build and evidence workflow

**Files:**
- Modify: .github/workflows/ci.yml
- Create: .github/workflows/windows-phase1.yml
- Modify: docs/platform-matrix.md
- Modify: docs/STATUS.md

- [ ] Add a Windows runner job that configures and builds the Windows adapter targets.
- [ ] Keep device-dependent acceptance outside CI and provide a command that records OS, CPU, GPU, display, encoder, network, and permission state.
- [ ] Update the platform matrix only with build evidence until a real Windows-to-Windows run exists.
- [ ] Record exact test output and the unresolved device gate.
- [ ] Commit with ci: add phase 1 windows build gate.

## Task 6: Phase 1 review gate

- [ ] Run device-independent tests locally.
- [ ] Run the Windows CI build and inspect all jobs.
- [ ] Run the two-device Windows LAN session for 10 minutes when the user supplies devices.
- [ ] Record capture, encode, send, receive, decode, present, bitrate, input latency, resolution change, and permission results.
- [ ] Mark Phase 1 complete only when all acceptance rows have evidence.
- [ ] Do not start Phase 2 before the Phase 1 acceptance gate passes.

