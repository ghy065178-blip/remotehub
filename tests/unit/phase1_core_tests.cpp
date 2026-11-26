#include "remote_control/capture.hpp"
#include "remote_control/input.hpp"
#include "remote_control/metrics.hpp"
#include "remote_control/transport.hpp"

#include <cstdlib>
#include <iostream>
#include <vector>

namespace {

int failures = 0;

void require(bool condition, const char* name) {
    if (!condition) {
        ++failures;
        std::cerr << "FAIL: " << name << '\n';
    }
}

}  // namespace

int main() {
    using namespace remote_control::capture;
    using namespace remote_control::input;
    using namespace remote_control::metrics;
    using namespace remote_control::transport;

    CaptureFrame frame{
        1,
        1000,
        1920,
        1080,
        60,
        {{0, 0, 1920, 20}},
    };
    require(is_valid_frame(frame), "valid frame metadata");
    frame.width = 0;
    require(!is_valid_frame(frame), "zero width frame rejected");

    DisplayGeometry display{
        0,
        0,
        1920,
        1080,
        remote_control::protocol::Orientation::Deg0,
        1.0,
    };
    const auto center = map_normalized_point(0.5, 0.5, display);
    require(center.has_value(), "center coordinate maps");
    if (center.has_value()) {
        require(center->x == 960 && center->y == 540, "center coordinate is physical");
    }

    display.orientation = remote_control::protocol::Orientation::Deg90;
    const auto rotated = map_normalized_point(0.0, 0.0, display);
    require(rotated.has_value(), "rotated coordinate maps");
    if (rotated.has_value()) {
        require(rotated->x == 1919 && rotated->y == 0, "90 degree rotation maps");
    }

    std::vector<KeyEvent> keys{{1, 65, true}, {2, 65, false}};
    require(has_valid_key_transitions(keys), "key press release sequence");
    keys.push_back({3, 65, false});
    require(!has_valid_key_transitions(keys), "duplicate release rejected");

    MetricsAccumulator metrics;
    metrics.record_capture();
    metrics.record_capture();
    metrics.record_encode();
    metrics.record_present();
    metrics.record_input_to_present(24.0);
    metrics.record_input_to_present(36.0);
    const MetricsSnapshot snapshot = metrics.snapshot();
    require(snapshot.capture_fps == 2, "capture count recorded");
    require(snapshot.encode_fps == 1, "encode count recorded");
    require(snapshot.present_fps == 1, "present count recorded");
    require(snapshot.input_to_present_ms == 30.0, "input latency average recorded");

    PacketHeader packet{"session-01", 7, 1000, PayloadType::Video, 4};
    require(validate_packet_header(packet, 4), "packet length validates");
    require(!validate_packet_header(packet, 3), "packet length mismatch rejected");

    if (failures != 0) {
        std::cerr << failures << " phase 1 core test(s) failed\n";
        return EXIT_FAILURE;
    }

    std::cout << "all phase 1 core tests passed\n";
    return EXIT_SUCCESS;
}

