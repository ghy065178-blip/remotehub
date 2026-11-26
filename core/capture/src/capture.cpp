#include "remote_control/capture.hpp"

namespace remote_control::capture {

bool is_valid_frame(const CaptureFrame& frame) {
    if (frame.frame_id == 0 || frame.timestamp_monotonic_ms == 0 ||
        frame.width == 0 || frame.height == 0 || frame.refresh_rate_hz == 0) {
        return false;
    }

    for (const DirtyRect& region : frame.dirty_regions) {
        if (region.x < 0 || region.y < 0 || region.width <= 0 ||
            region.height <= 0) {
            return false;
        }
        if (static_cast<std::uint64_t>(region.x) + region.width > frame.width ||
            static_cast<std::uint64_t>(region.y) + region.height > frame.height) {
            return false;
        }
    }

    return true;
}

}  // namespace remote_control::capture

