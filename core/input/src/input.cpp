#include "remote_control/input.hpp"

#include <cmath>
#include <unordered_set>

namespace remote_control::input {

std::optional<MappedPoint> map_normalized_point(
    double normalized_x,
    double normalized_y,
    const DisplayGeometry& display) {
    if (normalized_x < 0.0 || normalized_x > 1.0 ||
        normalized_y < 0.0 || normalized_y > 1.0 || display.width == 0 ||
        display.height == 0 || display.scale <= 0.0) {
        return std::nullopt;
    }

    const double width = static_cast<double>(display.width - 1);
    const double height = static_cast<double>(display.height - 1);
    double x = normalized_x;
    double y = normalized_y;

    switch (display.orientation) {
    case protocol::Orientation::Deg0:
        break;
    case protocol::Orientation::Deg90:
        x = 1.0 - normalized_y;
        y = normalized_x;
        break;
    case protocol::Orientation::Deg180:
        x = 1.0 - normalized_x;
        y = 1.0 - normalized_y;
        break;
    case protocol::Orientation::Deg270:
        x = normalized_y;
        y = 1.0 - normalized_x;
        break;
    }

    return MappedPoint{
        display.origin_x + static_cast<std::int32_t>(std::lround(x * width)),
        display.origin_y + static_cast<std::int32_t>(std::lround(y * height)),
    };
}

bool has_valid_key_transitions(const std::vector<KeyEvent>& events) {
    std::uint64_t previous_sequence = 0;
    std::unordered_set<std::int32_t> pressed_keys;

    for (const KeyEvent& event : events) {
        if (event.sequence == 0 || event.sequence <= previous_sequence ||
            event.key_code < 0) {
            return false;
        }
        previous_sequence = event.sequence;

        if (event.pressed) {
            if (!pressed_keys.insert(event.key_code).second) {
                return false;
            }
        } else if (!pressed_keys.erase(event.key_code)) {
            return false;
        }
    }

    return true;
}

}  // namespace remote_control::input

