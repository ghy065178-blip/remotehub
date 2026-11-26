#include "remote_control/transport.hpp"

#include <algorithm>
#include <limits>

namespace remote_control::transport {
namespace {

constexpr std::uint8_t kVersion = 1;
constexpr std::size_t kFixedHeaderSize = 1 + 1 + 2 + 8 + 8 + 4;

void append_u16(std::vector<std::uint8_t>& output, std::uint16_t value) {
    output.push_back(static_cast<std::uint8_t>((value >> 8) & 0xff));
    output.push_back(static_cast<std::uint8_t>(value & 0xff));
}

void append_u32(std::vector<std::uint8_t>& output, std::uint32_t value) {
    for (int shift = 24; shift >= 0; shift -= 8) {
        output.push_back(static_cast<std::uint8_t>((value >> shift) & 0xff));
    }
}

void append_u64(std::vector<std::uint8_t>& output, std::uint64_t value) {
    for (int shift = 56; shift >= 0; shift -= 8) {
        output.push_back(static_cast<std::uint8_t>((value >> shift) & 0xff));
    }
}

bool read_u16(
    std::span<const std::uint8_t> bytes,
    std::size_t& offset,
    std::uint16_t& value) {
    if (offset + 2 > bytes.size()) {
        return false;
    }
    value = static_cast<std::uint16_t>(bytes[offset] << 8 | bytes[offset + 1]);
    offset += 2;
    return true;
}

bool read_u32(
    std::span<const std::uint8_t> bytes,
    std::size_t& offset,
    std::uint32_t& value) {
    if (offset + 4 > bytes.size()) {
        return false;
    }
    value = 0;
    for (int index = 0; index < 4; ++index) {
        value = (value << 8) | bytes[offset + index];
    }
    offset += 4;
    return true;
}

bool read_u64(
    std::span<const std::uint8_t> bytes,
    std::size_t& offset,
    std::uint64_t& value) {
    if (offset + 8 > bytes.size()) {
        return false;
    }
    value = 0;
    for (int index = 0; index < 8; ++index) {
        value = (value << 8) | bytes[offset + index];
    }
    offset += 8;
    return true;
}

std::uint8_t payload_type_value(PayloadType type) {
    switch (type) {
    case PayloadType::Video:
        return 1;
    case PayloadType::Input:
        return 2;
    case PayloadType::Control:
        return 3;
    }
    return 0;
}

bool payload_type_from_value(std::uint8_t value, PayloadType& type) {
    switch (value) {
    case 1:
        type = PayloadType::Video;
        return true;
    case 2:
        type = PayloadType::Input;
        return true;
    case 3:
        type = PayloadType::Control;
        return true;
    default:
        return false;
    }
}

}  // namespace

bool validate_packet_header(
    const PacketHeader& header,
    std::uint32_t actual_payload_size) {
    if (header.session_id.empty() || header.session_id.size() > 65535 ||
        header.sequence == 0 || header.timestamp_monotonic_ms == 0 ||
        header.payload_size != actual_payload_size ||
        header.payload_size > 64U * 1024U * 1024U ||
        payload_type_value(header.payload_type) == 0) {
        return false;
    }
    return true;
}

std::vector<std::uint8_t> encode_packet_header(const PacketHeader& header) {
    if (!validate_packet_header(header, header.payload_size)) {
        return {};
    }

    std::vector<std::uint8_t> output;
    output.reserve(kFixedHeaderSize + header.session_id.size());
    output.push_back(kVersion);
    output.push_back(payload_type_value(header.payload_type));
    append_u16(output, static_cast<std::uint16_t>(header.session_id.size()));
    append_u64(output, header.sequence);
    append_u64(output, header.timestamp_monotonic_ms);
    append_u32(output, header.payload_size);
    output.insert(output.end(), header.session_id.begin(), header.session_id.end());
    return output;
}

std::vector<std::uint8_t> encode_packet(
    const PacketHeader& header,
    std::span<const std::uint8_t> payload) {
    if (payload.size() > std::numeric_limits<std::uint32_t>::max()) {
        return {};
    }
    PacketHeader sized_header = header;
    sized_header.payload_size = static_cast<std::uint32_t>(payload.size());
    std::vector<std::uint8_t> output = encode_packet_header(sized_header);
    if (output.empty()) {
        return {};
    }
    output.insert(output.end(), payload.begin(), payload.end());
    return output;
}

bool decode_packet(
    std::span<const std::uint8_t> packet,
    PacketHeader& header,
    std::vector<std::uint8_t>& payload) {
    if (packet.size() < kFixedHeaderSize) {
        return false;
    }

    std::size_t offset = 0;
    if (packet[offset++] != kVersion) {
        return false;
    }

    if (!payload_type_from_value(packet[offset++], header.payload_type)) {
        return false;
    }

    std::uint16_t session_size = 0;
    if (!read_u16(packet, offset, session_size)) {
        return false;
    }
    if (!read_u64(packet, offset, header.sequence) ||
        !read_u64(packet, offset, header.timestamp_monotonic_ms) ||
        !read_u32(packet, offset, header.payload_size)) {
        return false;
    }

    if (offset + session_size > packet.size()) {
        return false;
    }
    header.session_id.assign(
        reinterpret_cast<const char*>(packet.data() + offset),
        session_size);
    offset += session_size;

    if (header.payload_size > packet.size() - offset) {
        return false;
    }
    if (packet.size() - offset != header.payload_size) {
        return false;
    }

    payload.assign(packet.begin() + static_cast<std::ptrdiff_t>(offset), packet.end());
    return validate_packet_header(header, header.payload_size);
}

}  // namespace remote_control::transport

