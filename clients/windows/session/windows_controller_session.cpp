#include "windows_controller_session.hpp"

#include <utility>

namespace remote_control::clients::windows::session {

bool WindowsControllerSession::begin(std::string session_id) {
    if (state_ != remote_control::protocol::SessionState::New ||
        session_id.empty()) {
        return false;
    }
    session_id_ = std::move(session_id);
    state_ = remote_control::protocol::SessionState::Pairing;
    state_ = remote_control::protocol::SessionState::AwaitingTargetConfirmation;
    return true;
}

bool WindowsControllerSession::target_confirmed() {
    if (state_ !=
        remote_control::protocol::SessionState::AwaitingTargetConfirmation) {
        return false;
    }
    state_ = remote_control::protocol::SessionState::Active;
    return true;
}

bool WindowsControllerSession::can_send_input(
    const remote_control::protocol::InputEvent& event) const {
    return state_ == remote_control::protocol::SessionState::Active &&
           event.session_id == session_id_;
}

void WindowsControllerSession::end() {
    if (state_ == remote_control::protocol::SessionState::Active) {
        state_ = remote_control::protocol::SessionState::Ending;
        state_ = remote_control::protocol::SessionState::Ended;
    }
}

remote_control::protocol::SessionState WindowsControllerSession::state() const noexcept {
    return state_;
}

const std::string& WindowsControllerSession::session_id() const noexcept {
    return session_id_;
}

}  // namespace remote_control::clients::windows::session

