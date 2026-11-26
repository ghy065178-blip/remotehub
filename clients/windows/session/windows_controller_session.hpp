#pragma once

#include "remote_control/protocol.hpp"

#include <cstdint>
#include <string>

namespace remote_control::clients::windows::session {

class WindowsControllerSession {
public:
    bool begin(std::string session_id);
    bool target_confirmed();
    bool can_send_input(
        const remote_control::protocol::InputEvent& event) const;
    void end();

    remote_control::protocol::SessionState state() const noexcept;
    const std::string& session_id() const noexcept;

private:
    remote_control::protocol::SessionState state_ =
        remote_control::protocol::SessionState::New;
    std::string session_id_;
};

}  // namespace remote_control::clients::windows::session

