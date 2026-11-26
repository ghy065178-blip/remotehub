#pragma once

#include "remote_control/protocol.hpp"

#include <cstdint>
#include <optional>
#include <vector>

namespace remote_control::input {

struct DisplayGeometry {
    std::int32_t origin_x;
    std::int32_t origin_y;
    std::uint32_t width;
    std::uint32_t height;
    protocol::Orientation orientation;
    double scale;
};

struct MappedPoint {
    std::int32_t x;
    std::int32_t y;
};

struct KeyEvent {
    std::uint64_t sequence;
    std::int32_t key_code;
    bool pressed;
};

std::optional<MappedPoint> map_normalized_point(
    double normalized_x,
    double normalized_y,
    const DisplayGeometry& display);

bool has_valid_key_transitions(const std::vector<KeyEvent>& events);

}  // namespace remote_control::input

