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

