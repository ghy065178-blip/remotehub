#pragma once

#include <cstdint>
#include <span>
#include <string>
#include <vector>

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

std::vector<std::uint8_t> encode_packet_header(const PacketHeader& header);
std::vector<std::uint8_t> encode_packet(
    const PacketHeader& header,
    std::span<const std::uint8_t> payload);
bool decode_packet(
    std::span<const std::uint8_t> packet,
    PacketHeader& header,
    std::vector<std::uint8_t>& payload);

}  // namespace remote_control::transport

