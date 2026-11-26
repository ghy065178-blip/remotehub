#ifdef _WIN32

#include "desktop_duplication_capture.hpp"

#include <dxgi1_2.h>
#include <windows.h>
#include <wrl/client.h>

#include <chrono>
#include <cstring>
#include <memory>
#include <sstream>
#include <vector>

namespace remote_control::agent::windows::capture {
namespace {

std::string hresult_message(HRESULT result) {
    std::ostringstream stream;
    stream << "HRESULT 0x" << std::hex << static_cast<unsigned long>(result);
    return stream.str();
}

std::uint64_t monotonic_milliseconds() {
    const auto now = std::chrono::steady_clock::now().time_since_epoch();
    return static_cast<std::uint64_t>(
        std::chrono::duration_cast<std::chrono::milliseconds>(now).count());
}

}  // namespace

DesktopDuplicationCapture::DesktopDuplicationCapture(
    std::uint32_t output_index)
    : output_index_(output_index) {}

DesktopDuplicationCapture::~DesktopDuplicationCapture() {
    release_frame();
    reset_duplication();
}

bool DesktopDuplicationCapture::initialize() {
    reset_duplication();
    return create_duplication();
}

bool DesktopDuplicationCapture::create_duplication() {
    Microsoft::WRL::ComPtr<IDXGIFactory1> factory;
    HRESULT result = CreateDXGIFactory1(IID_PPV_ARGS(&factory));
    if (FAILED(result)) {
        return false;
    }

    result = factory->EnumAdapters1(0, &adapter_);
    if (FAILED(result)) {
        return false;
    }

    result = adapter_->EnumOutputs(output_index_, &output_);
    if (FAILED(result)) {
        return false;
    }

    Microsoft::WRL::ComPtr<IDXGIOutput1> output1;
    result = output_.As(&output1);
    if (FAILED(result)) {
        return false;
    }

    D3D_FEATURE_LEVEL feature_level{};
    result = D3D11CreateDevice(
        adapter_.Get(),
        D3D_DRIVER_TYPE_UNKNOWN,
        nullptr,
        D3D11_CREATE_DEVICE_BGRA_SUPPORT,
        nullptr,
        0,
        D3D11_SDK_VERSION,
        &device_,
        &feature_level,
        &context_);
    if (FAILED(result)) {
        return false;
    }

    result = output1->DuplicateOutput(device_.Get(), &duplication_);
    return SUCCEEDED(result);
}

void DesktopDuplicationCapture::reset_duplication() {
    if (frame_acquired_ && duplication_) {
        duplication_->ReleaseFrame();
    }
    frame_acquired_ = false;
    duplication_.Reset();
    context_.Reset();
    device_.Reset();
    output_.Reset();
    adapter_.Reset();
}

CapturedFrame DesktopDuplicationCapture::acquire_frame(
    std::uint32_t timeout_ms) {
    CapturedFrame result{
        CaptureStatus::Error,
        {},
        nullptr,
        "capture is not initialized",
    };
    if (!duplication_) {
        return result;
    }

    DXGI_OUTDUPL_FRAME_INFO frame_info{};
    Microsoft::WRL::ComPtr<IDXGIResource> resource;
    const HRESULT acquire_result =
        duplication_->AcquireNextFrame(timeout_ms, &frame_info, &resource);

    if (acquire_result == DXGI_ERROR_WAIT_TIMEOUT) {
        result.status = CaptureStatus::Timeout;
        result.error.clear();
        return result;
    }
    if (acquire_result == DXGI_ERROR_ACCESS_LOST) {
        reset_duplication();
        result.status = CaptureStatus::AccessLost;
        result.error = hresult_message(acquire_result);
        return result;
    }
    if (FAILED(acquire_result)) {
        result.error = hresult_message(acquire_result);
        return result;
    }

    Microsoft::WRL::ComPtr<ID3D11Texture2D> texture;
    const HRESULT query_result = resource.As(&texture);
    if (FAILED(query_result)) {
        duplication_->ReleaseFrame();
        result.error = hresult_message(query_result);
        return result;
    }

    DXGI_OUTDUPL_DESC description{};
    duplication_->GetDesc(&description);
    frame_acquired_ = true;

    result.status = CaptureStatus::FrameReady;
    result.texture = texture;
    result.metadata = remote_control::capture::CaptureFrame{
        next_frame_id_++,
        monotonic_milliseconds(),
        description.ModeDesc.Width,
        description.ModeDesc.Height,
        refresh_rate_hz(),
        dirty_regions(frame_info.TotalMetadataBufferSize),
    };
    result.error.clear();
    return result;
}

void DesktopDuplicationCapture::release_frame() {
    if (!frame_acquired_ || !duplication_) {
        return;
    }
    duplication_->ReleaseFrame();
    frame_acquired_ = false;
}

bool DesktopDuplicationCapture::initialized() const noexcept {
    return duplication_ != nullptr;
}

std::string DesktopDuplicationCapture::implementation_name() const {
    return "Windows Desktop Duplication API";
}

std::uint32_t DesktopDuplicationCapture::refresh_rate_hz() const {
    if (!output_) {
        return 0;
    }

    DXGI_OUTPUT_DESC description{};
    if (FAILED(output_->GetDesc(&description))) {
        return 0;
    }

    DEVMODEW mode{};
    mode.dmSize = sizeof(mode);
    if (!EnumDisplaySettingsW(
            description.DeviceName,
            ENUM_CURRENT_SETTINGS,
            &mode)) {
        return 0;
    }
    return mode.dmDisplayFrequency;
}

std::vector<remote_control::capture::DirtyRect>
DesktopDuplicationCapture::dirty_regions(std::uint32_t metadata_size) const {
    std::vector<remote_control::capture::DirtyRect> regions;
    if (metadata_size == 0 || !duplication_) {
        return regions;
    }

    std::vector<std::uint8_t> metadata(metadata_size);
    std::uint32_t bytes = metadata_size;
    if (FAILED(duplication_->GetFrameDirtyRects(
            metadata_size,
            reinterpret_cast<RECT*>(metadata.data()),
            &bytes))) {
        return regions;
    }

    const std::size_t count = bytes / sizeof(RECT);
    const auto* rectangles =
        reinterpret_cast<const RECT*>(metadata.data());
    regions.reserve(count);
    for (std::size_t index = 0; index < count; ++index) {
        const RECT& rectangle = rectangles[index];
        regions.push_back({
            rectangle.left,
            rectangle.top,
            rectangle.right - rectangle.left,
            rectangle.bottom - rectangle.top,
        });
    }
    return regions;
}

}  // namespace remote_control::agent::windows::capture

#endif

