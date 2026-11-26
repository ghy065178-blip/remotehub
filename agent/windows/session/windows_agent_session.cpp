#include "windows_agent_session.hpp"

#include <utility>

namespace remote_control::agent::windows::session {

bool WindowsAgentSession::begin_pairing(std::string session_id) {
    if (state_ != remote_control::protocol::SessionState::New ||
        session_id.empty()) {
        return false;
    }
    session_id_ = std::move(session_id);
    if (!remote_control::protocol::can_transition(
            state_,
            remote_control::protocol::SessionState::Pairing)) {
        return false;
    }
    state_ = remote_control::protocol::SessionState::Pairing;
    state_ = remote_control::protocol::SessionState::AwaitingTargetConfirmation;
    return true;
}

bool WindowsAgentSession::confirm_target() {
    if (state_ !=
        remote_control::protocol::SessionState::AwaitingTargetConfirmation) {
        return false;
    }
    state_ = remote_control::protocol::SessionState::Active;
    return true;
}

bool WindowsAgentSession::accept_input(
    const remote_control::protocol::InputEvent& event) {
    if (state_ != remote_control::protocol::SessionState::Active ||
        event.session_id != session_id_ ||
        event.sequence <= last_input_sequence_) {
        return false;
    }
    if (remote_control::protocol::validate_input_event(event, event.timestamp_monotonic_ms)
            .has_value()) {
        return false;
    }
    last_input_sequence_ = event.sequence;
    return true;
}

void WindowsAgentSession::end() {
    if (state_ == remote_control::protocol::SessionState::Active) {
        state_ = remote_control::protocol::SessionState::Ending;
        state_ = remote_control::protocol::SessionState::Ended;
    }
}

remote_control::protocol::SessionState WindowsAgentSession::state() const noexcept {
    return state_;
}

const std::string& WindowsAgentSession::session_id() const noexcept {
    return session_id_;
}

}  // namespace remote_control::agent::windows::session

