#include "remote_control/transport.hpp"

namespace remote_control::transport {

bool validate_packet_header(
    const PacketHeader& header,
    std::uint32_t actual_payload_size) {
    if (header.session_id.empty() || header.sequence == 0 ||
        header.timestamp_monotonic_ms == 0 ||
        header.payload_size != actual_payload_size ||
        header.payload_size > 64U * 1024U * 1024U) {
        return false;
    }

    switch (header.payload_type) {
    case PayloadType::Video:
    case PayloadType::Input:
    case PayloadType::Control:
        return true;
    }
    return false;
}

}  // namespace remote_control::transport

