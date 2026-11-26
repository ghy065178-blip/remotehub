#pragma once

#ifdef _WIN32

#include "remote_control/capture.hpp"

#include <d3d11.h>
#include <dxgi1_2.h>
#include <wrl/client.h>

#include <cstdint>
#include <string>
#include <vector>

namespace remote_control::agent::windows::capture {

enum class CaptureStatus {
    FrameReady,
    Timeout,
    AccessLost,
    Error,
};

struct CapturedFrame {
    CaptureStatus status;
    remote_control::capture::CaptureFrame metadata;
    Microsoft::WRL::ComPtr<ID3D11Texture2D> texture;
    std::string error;
};

class DesktopDuplicationCapture {
public:
    explicit DesktopDuplicationCapture(std::uint32_t output_index = 0);
    ~DesktopDuplicationCapture();

    DesktopDuplicationCapture(const DesktopDuplicationCapture&) = delete;
    DesktopDuplicationCapture& operator=(const DesktopDuplicationCapture&) = delete;

    bool initialize();
    CapturedFrame acquire_frame(std::uint32_t timeout_ms);
    void release_frame();
    bool initialized() const noexcept;
    std::string implementation_name() const;

private:
    bool create_duplication();
    void reset_duplication();
    std::uint32_t refresh_rate_hz() const;
    std::vector<remote_control::capture::DirtyRect> dirty_regions(
        std::uint32_t metadata_size) const;

    std::uint32_t output_index_;
    std::uint64_t next_frame_id_ = 1;
    bool frame_acquired_ = false;

    Microsoft::WRL::ComPtr<IDXGIAdapter1> adapter_;
    Microsoft::WRL::ComPtr<ID3D11Device> device_;
    Microsoft::WRL::ComPtr<ID3D11DeviceContext> context_;
    Microsoft::WRL::ComPtr<IDXGIOutput> output_;
    Microsoft::WRL::ComPtr<IDXGIOutputDuplication> duplication_;
};

}  // namespace remote_control::agent::windows::capture

#endif

