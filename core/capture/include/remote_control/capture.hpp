#pragma once

#include <cstdint>
#include <vector>

namespace remote_control::capture {

struct DirtyRect {
    std::int32_t x;
    std::int32_t y;
    std::int32_t width;
    std::int32_t height;
};

struct CaptureFrame {
    std::uint64_t frame_id;
    std::uint64_t timestamp_monotonic_ms;
    std::uint32_t width;
    std::uint32_t height;
    std::uint32_t refresh_rate_hz;
    std::vector<DirtyRect> dirty_regions;
};

bool is_valid_frame(const CaptureFrame& frame);

}  // namespace remote_control::capture

