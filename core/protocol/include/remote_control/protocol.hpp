#pragma once

#include <cstdint>
#include <optional>
#include <string>
#include <string_view>

namespace remote_control::protocol {

enum class EventType {
    PointerMove,
    PointerButton,
    Wheel,
    KeyDown,
    KeyUp,
    TouchStart,
    TouchMove,
    TouchEnd,
};

enum class Orientation {
    Deg0,
    Deg90,
    Deg180,
    Deg270,
};

enum class SessionState {
    New,
    Pairing,
    AwaitingTargetConfirmation,
    Active,
    Ending,
    Ended,
};

struct InputEvent {
    std::string session_id;
    std::uint64_t sequence;
    std::uint64_t timestamp_monotonic_ms;
    std::string display_id;
    EventType event_type;
    double normalized_x;
    double normalized_y;
    std::uint32_t pointer_id;
    std::int32_t button_or_key_code;
    std::uint32_t modifiers;
    Orientation orientation;
    std::string capability_token;
};

std::string encode_input_event(const InputEvent& event);
std::optional<InputEvent> decode_input_event(std::string_view json);
std::optional<std::string> validate_input_event(
    const InputEvent& event,
    std::uint64_t now_ms);
bool can_transition(SessionState from, SessionState to);

}  // namespace remote_control::protocol

