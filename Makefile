export GOCACHE := $(CURDIR)/.cache/go-build
export GOMODCACHE := $(CURDIR)/.cache/go-mod
export GOPATH := $(CURDIR)/.cache/gopath
export GOTOOLCHAIN := local
export GOFLAGS := -mod=mod

CXX ?= c++
BUILD_DIR ?= build
CXXFLAGS ?= -std=c++20 -Wall -Wextra -Wpedantic
PROTO_INCLUDE := core/protocol/include
PROTO_SOURCES := core/protocol/src/protocol.cpp
TEST_SOURCE := tests/unit/protocol_tests.cpp
TEST_BINARY := $(BUILD_DIR)/remote_control_protocol_tests
PHASE1_INCLUDE_DIRS := -Icore/capture/include -Icore/input/include -Icore/metrics/include -Icore/transport/include -Icore/protocol/include
PHASE1_SOURCES := core/capture/src/capture.cpp core/input/src/input.cpp core/metrics/src/metrics.cpp core/transport/src/transport.cpp core/protocol/src/protocol.cpp agent/windows/session/windows_agent_session.cpp clients/windows/session/windows_controller_session.cpp
PHASE1_TEST_SOURCE := tests/unit/phase1_core_tests.cpp
PHASE1_TEST_BINARY := $(BUILD_DIR)/remote_control_phase1_core_tests

.PHONY: test phase1-test docs upstream-check go-test go-build go-cross dualstack-test package server-test ci clean

$(TEST_BINARY): $(PROTO_SOURCES) $(TEST_SOURCE) core/protocol/include/remote_control/protocol.hpp
	@mkdir -p $(BUILD_DIR)
	$(CXX) $(CXXFLAGS) -I$(PROTO_INCLUDE) $(PROTO_SOURCES) $(TEST_SOURCE) -o $(TEST_BINARY)

test: $(TEST_BINARY)
	$(TEST_BINARY)

$(PHASE1_TEST_BINARY): $(PHASE1_SOURCES) $(PHASE1_TEST_SOURCE)
	@mkdir -p $(BUILD_DIR)
	$(CXX) $(CXXFLAGS) $(PHASE1_INCLUDE_DIRS) -Iagent/windows/session -Iclients/windows/session $(PHASE1_SOURCES) $(PHASE1_TEST_SOURCE) -o $(PHASE1_TEST_BINARY)

phase1-test: $(PHASE1_TEST_BINARY)
	$(PHASE1_TEST_BINARY)

docs:
	python3 scripts/validate_docs.py

upstream-check:
	python3 scripts/check_upstream_versions.py

go-test:
	@if ! command -v go >/dev/null 2>&1; then \
		echo "Go toolchain is required for go-test" >&2; \
		exit 1; \
	fi
	@unformatted=$$(gofmt -l pkg control-plane host-agent console desktop-shell cmd tests 2>/dev/null); \
	if [ -n "$$unformatted" ]; then \
		echo "unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	go vet ./...
	go test ./...

go-build:
	@mkdir -p $(BUILD_DIR)/bin
	go build -o $(BUILD_DIR)/bin/hub-api ./cmd/hub-api
	go build -o $(BUILD_DIR)/bin/remotehub-agent ./cmd/remotehub-agent
	go build -o $(BUILD_DIR)/bin/remotehub ./cmd/remotehub

go-cross:
	GOOS=windows GOARCH=amd64 go build ./...
	GOOS=darwin GOARCH=arm64 go build ./...

dualstack-test: docs upstream-check go-test go-cross

package:
	python3 packaging/build_release.py

server-test:
	@if ! command -v go >/dev/null 2>&1; then \
		echo "Go toolchain is required for server-test" >&2; \
		exit 1; \
	fi
	cd server/signaling && go test ./...

ci: docs test upstream-check go-test server-test

clean:
	rm -rf $(BUILD_DIR)
