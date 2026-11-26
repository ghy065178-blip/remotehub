#ifdef _WIN32

#include "send_input_adapter.hpp"

#include <algorithm>
#include <limits>

namespace remote_control::agent::windows::input {

bool SendInputAdapter::set_session_active(bool active) {
    if (!active) {
        release_all_keys();
    }
    session_active_ = active;
    return true;
}

bool SendInputAdapter::send_pointer_move(
    const remote_control::input::MappedPoint& point,
    const remote_control::input::DisplayGeometry& display) {
    if (!session_active_ || display.width < 2 || display.height < 2) {
        return false;
    }

    const auto clamp_absolute = [](double value) -> LONG {
        const double clamped = std::clamp(value, 0.0, 65535.0);
        return static_cast<LONG>(clamped);
    };
    const double x = static_cast<double>(point.x - display.origin_x) /
                     static_cast<double>(display.width - 1);
    const double y = static_cast<double>(point.y - display.origin_y) /
                     static_cast<double>(display.height - 1);

    INPUT input{};
    input.type = INPUT_MOUSE;
    input.mi.dx = clamp_absolute(x * 65535.0);
    input.mi.dy = clamp_absolute(y * 65535.0);
    input.mi.dwFlags = MOUSEEVENTF_MOVE | MOUSEEVENTF_ABSOLUTE;
    return send(input);
}

bool SendInputAdapter::send_button(MouseButton button, bool pressed) {
    if (!session_active_) {
        return false;
    }

    DWORD flags = 0;
    switch (button) {
    case MouseButton::Left:
        flags = pressed ? MOUSEEVENTF_LEFTDOWN : MOUSEEVENTF_LEFTUP;
        break;
    case MouseButton::Right:
        flags = pressed ? MOUSEEVENTF_RIGHTDOWN : MOUSEEVENTF_RIGHTUP;
        break;
    case MouseButton::Middle:
        flags = pressed ? MOUSEEVENTF_MIDDLEDOWN : MOUSEEVENTF_MIDDLEUP;
        break;
    }

    INPUT input{};
    input.type = INPUT_MOUSE;
    input.mi.dwFlags = flags;
    return send(input);
}

bool SendInputAdapter::send_key(
    std::uint16_t virtual_key,
    bool pressed) {
    if (!session_active_ || virtual_key == 0) {
        return false;
    }

    if (pressed) {
        if (!pressed_keys_.insert(virtual_key).second) {
            return false;
        }
    } else if (!pressed_keys_.erase(virtual_key)) {
        return false;
    }

    INPUT input{};
    input.type = INPUT_KEYBOARD;
    input.ki.wVk = static_cast<WORD>(virtual_key);
    input.ki.dwFlags = pressed ? 0 : KEYEVENTF_KEYUP;
    if (!send(input)) {
        if (pressed) {
            pressed_keys_.erase(virtual_key);
        } else {
            pressed_keys_.insert(virtual_key);
        }
        return false;
    }
    return true;
}

void SendInputAdapter::release_all_keys() {
    for (const std::uint16_t virtual_key : pressed_keys_) {
        INPUT input{};
        input.type = INPUT_KEYBOARD;
        input.ki.wVk = static_cast<WORD>(virtual_key);
        input.ki.dwFlags = KEYEVENTF_KEYUP;
        send(input);
    }
    pressed_keys_.clear();
}

bool SendInputAdapter::session_active() const noexcept {
    return session_active_;
}

bool SendInputAdapter::send(const INPUT& input) {
    return SendInput(1, &input, sizeof(INPUT)) == 1;
}

}  // namespace remote_control::agent::windows::input

#endif

