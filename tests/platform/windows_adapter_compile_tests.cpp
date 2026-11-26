#ifdef _WIN32

#include "desktop_duplication_capture.hpp"
#include "media_foundation_h264_encoder.hpp"
#include "send_input_adapter.hpp"

int main() {
    remote_control::agent::windows::capture::DesktopDuplicationCapture capture;
    remote_control::agent::windows::encoding::MediaFoundationH264Encoder encoder;
    remote_control::agent::windows::input::SendInputAdapter input;

    if (capture.initialized() || encoder.initialized() || input.session_active()) {
        return 1;
    }
    return 0;
}

#else

int main() {
    return 0;
}

#endif

