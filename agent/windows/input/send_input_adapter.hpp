#pragma once

#ifdef _WIN32

#include "remote_control/input.hpp"

#include <windows.h>

#include <cstdint>
#include <unordered_set>

namespace remote_control::agent::windows::input {

enum class MouseButton {
    Left,
    Right,
    Middle,
};

class SendInputAdapter {
public:
    bool set_session_active(bool active);
    bool send_pointer_move(
        const remote_control::input::MappedPoint& point,
        const remote_control::input::DisplayGeometry& display);
    bool send_button(MouseButton button, bool pressed);
    bool send_key(std::uint16_t virtual_key, bool pressed);
    void release_all_keys();
    bool session_active() const noexcept;

private:
    bool send(const INPUT& input);
    bool session_active_ = false;
    std::unordered_set<std::uint16_t> pressed_keys_;
};

}  // namespace remote_control::agent::windows::input

#endif

