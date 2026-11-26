#include "remote_control/capture.hpp"
#include "remote_control/input.hpp"
#include "remote_control/metrics.hpp"
#include "remote_control/transport.hpp"
#include "windows_agent_session.hpp"
#include "windows_controller_session.hpp"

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

    const std::vector<std::uint8_t> payload{1, 2, 3, 4};
    const std::vector<std::uint8_t> wire = encode_packet(packet, payload);
    PacketHeader decoded_header{};
    std::vector<std::uint8_t> decoded_payload;
    require(
        decode_packet(wire, decoded_header, decoded_payload),
        "packet round trips");
    require(decoded_header.session_id == packet.session_id, "packet session round trips");
    require(decoded_payload == payload, "packet payload round trips");

    const remote_control::protocol::InputEvent event{
        "session-01",
        1,
        1000,
        "display-1",
        remote_control::protocol::EventType::PointerMove,
        0.5,
        0.5,
        1,
        0,
        0,
        remote_control::protocol::Orientation::Deg0,
        "token",
    };
    remote_control::agent::windows::session::WindowsAgentSession agent;
    remote_control::clients::windows::session::WindowsControllerSession controller;
    require(agent.begin_pairing("session-01"), "agent enters pairing");
    require(controller.begin("session-01"), "controller enters pairing");
    require(!controller.can_send_input(event), "controller blocks input before confirmation");
    require(agent.confirm_target(), "agent confirms target");
    require(controller.target_confirmed(), "controller observes confirmation");
    require(agent.accept_input(event), "agent accepts confirmed input");
    require(!agent.accept_input(event), "agent rejects duplicate input");
    agent.end();
    controller.end();
    require(
        agent.state() == remote_control::protocol::SessionState::Ended,
        "agent ends session");
    require(
        controller.state() == remote_control::protocol::SessionState::Ended,
        "controller ends session");

    if (failures != 0) {
        std::cerr << failures << " phase 1 core test(s) failed\n";
        return EXIT_FAILURE;
    }

    std::cout << "all phase 1 core tests passed\n";
    return EXIT_SUCCESS;
}

