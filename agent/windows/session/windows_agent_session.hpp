#pragma once

#include "remote_control/protocol.hpp"

#include <cstdint>
#include <string>

namespace remote_control::agent::windows::session {

class WindowsAgentSession {
public:
    bool begin_pairing(std::string session_id);
    bool confirm_target();
    bool accept_input(const remote_control::protocol::InputEvent& event);
    void end();

    remote_control::protocol::SessionState state() const noexcept;
    const std::string& session_id() const noexcept;

private:
    remote_control::protocol::SessionState state_ =
        remote_control::protocol::SessionState::New;
    std::string session_id_;
    std::uint64_t last_input_sequence_ = 0;
};

}  // namespace remote_control::agent::windows::session

