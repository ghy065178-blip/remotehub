#pragma once

#include <cstdint>
#include <string>

namespace remote_control::transport {

enum class PayloadType {
    Video,
    Input,
    Control,
};

struct PacketHeader {
    std::string session_id;
    std::uint64_t sequence;
    std::uint64_t timestamp_monotonic_ms;
    PayloadType payload_type;
    std::uint32_t payload_size;
};

bool validate_packet_header(
    const PacketHeader& header,
    std::uint32_t actual_payload_size);

}  // namespace remote_control::transport

