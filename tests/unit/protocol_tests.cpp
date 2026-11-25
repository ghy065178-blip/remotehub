#include "remote_control/protocol.hpp"

#include <cstdlib>
#include <iostream>
#include <string>

namespace {

int failures = 0;

void require(bool condition, const char* name) {
    if (!condition) {
        ++failures;
        std::cerr << "FAIL: " << name << '\n';
    }
}

remote_control::protocol::InputEvent valid_pointer_event() {
    using namespace remote_control::protocol;
    return InputEvent{
        "session-01",
        1,
        1000,
        "display-1",
        EventType::PointerMove,
        0.25,
        0.75,
        7,
        0,
        3,
        Orientation::Deg0,
        "capability-01",
    };
}

}  // namespace

int main() {
    using namespace remote_control::protocol;

    const InputEvent event = valid_pointer_event();
    const std::string encoded = encode_input_event(event);
    const auto decoded = decode_input_event(encoded);

    require(decoded.has_value(), "valid event decodes");
    if (decoded.has_value()) {
        require(decoded->session_id == event.session_id, "session id round trips");
        require(decoded->sequence == event.sequence, "sequence round trips");
        require(decoded->normalized_x == event.normalized_x, "x coordinate round trips");
        require(decoded->normalized_y == event.normalized_y, "y coordinate round trips");
        require(decoded->event_type == event.event_type, "event type round trips");
        require(decoded->orientation == event.orientation, "orientation round trips");
    }

    InputEvent escaped = event;
    escaped.session_id = "session\nbreak";
    const auto escaped_round_trip = decode_input_event(encode_input_event(escaped));
    require(escaped_round_trip.has_value(), "escaped strings decode");
    if (escaped_round_trip.has_value()) {
        require(escaped_round_trip->session_id == escaped.session_id,
                "escaped strings round trip");
    }

    require(!validate_input_event(event, 1000).has_value(), "valid event validates");

    InputEvent future = event;
    future.timestamp_monotonic_ms = 2501;
    require(validate_input_event(future, 1000).has_value(), "future timestamp is rejected");

    InputEvent bad_coordinate = event;
    bad_coordinate.normalized_x = -0.01;
    require(validate_input_event(bad_coordinate, 1000).has_value(), "invalid coordinate is rejected");

    InputEvent missing_session = event;
    missing_session.session_id.clear();
    require(validate_input_event(missing_session, 1000).has_value(),
            "missing session is rejected");

    InputEvent zero_sequence = event;
    zero_sequence.sequence = 0;
    require(validate_input_event(zero_sequence, 1000).has_value(),
            "zero sequence is rejected");

    InputEvent missing_capability = event;
    missing_capability.capability_token.clear();
    require(validate_input_event(missing_capability, 1000).has_value(),
            "missing capability is rejected");

    require(!decode_input_event("{}").has_value(), "missing fields are rejected");
    require(!decode_input_event(encoded.substr(0, encoded.size() - 1) + ",\"sequence\":2}").has_value(),
            "duplicate fields are rejected");
    require(!decode_input_event(encoded + " trailing").has_value(),
            "trailing data is rejected");

    require(can_transition(SessionState::New, SessionState::Pairing), "new enters pairing");
    require(!can_transition(SessionState::New, SessionState::Active), "new cannot skip confirmation");
    require(can_transition(SessionState::AwaitingTargetConfirmation, SessionState::Active),
            "confirmation activates session");
    require(!can_transition(SessionState::Ended, SessionState::Active), "ended session cannot reactivate");

    if (failures != 0) {
        std::cerr << failures << " protocol test(s) failed\n";
        return EXIT_FAILURE;
    }

    std::cout << "all protocol tests passed\n";
    return EXIT_SUCCESS;
}

