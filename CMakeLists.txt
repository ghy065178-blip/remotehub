cmake_minimum_required(VERSION 3.20)

project(remote_control LANGUAGES CXX)

enable_testing()

add_library(remote_control_protocol
    core/protocol/src/protocol.cpp
)

target_include_directories(remote_control_protocol
    PUBLIC
        core/protocol/include
)

target_compile_features(remote_control_protocol PUBLIC cxx_std_20)

if(MSVC)
    target_compile_options(remote_control_protocol PRIVATE /W4 /permissive-)
else()
    target_compile_options(remote_control_protocol PRIVATE -Wall -Wextra -Wpedantic)
endif()

add_executable(remote_control_protocol_tests
    tests/unit/protocol_tests.cpp
)

target_link_libraries(remote_control_protocol_tests
    PRIVATE
        remote_control_protocol
)

if(NOT MSVC)
    target_compile_options(remote_control_protocol_tests PRIVATE -Wall -Wextra -Wpedantic)
endif()

add_test(
    NAME protocol_tests
    COMMAND remote_control_protocol_tests
)

add_library(remote_control_phase1_core
    core/capture/src/capture.cpp
    core/input/src/input.cpp
    core/metrics/src/metrics.cpp
    core/transport/src/transport.cpp
    agent/windows/session/windows_agent_session.cpp
    clients/windows/session/windows_controller_session.cpp
)

target_include_directories(remote_control_phase1_core
    PUBLIC
        core/capture/include
        core/input/include
        core/metrics/include
        core/transport/include
        core/protocol/include
        agent/windows/session
        clients/windows/session
)

target_compile_features(remote_control_phase1_core PUBLIC cxx_std_20)

if(MSVC)
    target_compile_options(remote_control_phase1_core PRIVATE /W4 /permissive-)
else()
    target_compile_options(remote_control_phase1_core PRIVATE -Wall -Wextra -Wpedantic)
endif()

target_link_libraries(remote_control_phase1_core
    PUBLIC
        remote_control_protocol
)

add_executable(remote_control_phase1_core_tests
    tests/unit/phase1_core_tests.cpp
)

target_link_libraries(remote_control_phase1_core_tests
    PRIVATE
        remote_control_phase1_core
)

if(NOT MSVC)
    target_compile_options(remote_control_phase1_core_tests PRIVATE -Wall -Wextra -Wpedantic)
endif()

add_test(
    NAME phase1_core_tests
    COMMAND remote_control_phase1_core_tests
)

if(WIN32)
    add_library(remote_control_windows_adapters
        agent/windows/capture/desktop_duplication_capture.cpp
        agent/windows/encoding/media_foundation_h264_encoder.cpp
        agent/windows/input/send_input_adapter.cpp
    )

    target_include_directories(remote_control_windows_adapters
        PUBLIC
            agent/windows/capture
            agent/windows/encoding
            agent/windows/input
            core/capture/include
            core/input/include
            core/metrics/include
            core/transport/include
            core/protocol/include
    )

    target_compile_features(remote_control_windows_adapters PUBLIC cxx_std_20)
    target_compile_definitions(
        remote_control_windows_adapters
        PRIVATE
            WIN32_LEAN_AND_MEAN
            NOMINMAX
    )
    target_link_libraries(remote_control_windows_adapters
        PUBLIC
            remote_control_phase1_core
            d3d11
            dxgi
            mfplat
            mfreadwrite
            mfuuid
            ole32
    )

    add_executable(remote_control_windows_adapter_compile_tests
        tests/platform/windows_adapter_compile_tests.cpp
    )
    target_link_libraries(remote_control_windows_adapter_compile_tests
        PRIVATE
            remote_control_windows_adapters
    )
    add_test(
        NAME windows_adapter_compile_tests
        COMMAND remote_control_windows_adapter_compile_tests
    )
endif()

