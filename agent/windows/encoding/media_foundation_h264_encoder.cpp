#ifdef _WIN32

#include "media_foundation_h264_encoder.hpp"

#include <icodecapi.h>
#include <codecapi.h>
#include <mferror.h>
#include <mfapi.h>
#include <mfidl.h>
#include <mftransform.h>
#include <mfapi.h>
#include <windows.h>
#include <wrl/client.h>

#include <algorithm>
#include <cstring>
#include <propvarutil.h>
#include <vector>

namespace remote_control::agent::windows::encoding {
namespace {

bool set_ratio(
    IMFMediaType* type,
    REFGUID key,
    std::uint32_t numerator,
    std::uint32_t denominator) {
    return SUCCEEDED(MFSetAttributeRatio(
        type,
        key,
        numerator,
        denominator));
}

bool set_size(
    IMFMediaType* type,
    REFGUID key,
    std::uint32_t width,
    std::uint32_t height) {
    return SUCCEEDED(MFSetAttributeSize(type, key, width, height));
}

}  // namespace

MediaFoundationH264Encoder::~MediaFoundationH264Encoder() {
    shutdown();
}

bool MediaFoundationH264Encoder::initialize(const EncoderConfig& config) {
    shutdown();
    config_ = config;
    if (config.width == 0 || config.height == 0 ||
        config.frame_rate == 0 || config.bitrate_bps == 0) {
        return false;
    }

    const HRESULT com_result = CoInitializeEx(nullptr, COINIT_MULTITHREADED);
    if (SUCCEEDED(com_result)) {
        com_initialized_ = true;
    } else if (com_result != RPC_E_CHANGED_MODE) {
        return false;
    }

    if (FAILED(MFStartup(MF_VERSION))) {
        shutdown();
        return false;
    }
    mf_started_ = true;

    MFT_REGISTER_TYPE_INFO output_info{
        MFMediaType_Video,
        MFVideoFormat_H264,
    };
    IMFActivate** activations = nullptr;
    std::uint32_t count = 0;
    HRESULT result = MFTEnumEx(
        MFT_CATEGORY_VIDEO_ENCODER,
        MFT_ENUM_FLAG_HARDWARE | MFT_ENUM_FLAG_SORTANDFILTER,
        nullptr,
        &output_info,
        &activations,
        &count);
    if (FAILED(result) || count == 0) {
        if (activations != nullptr) {
            CoTaskMemFree(activations);
        }
        result = MFTEnumEx(
            MFT_CATEGORY_VIDEO_ENCODER,
            MFT_ENUM_FLAG_SORTANDFILTER,
            nullptr,
            &output_info,
            &activations,
            &count);
    }
    if (FAILED(result) || count == 0) {
        if (activations != nullptr) {
            CoTaskMemFree(activations);
        }
        shutdown();
        return false;
    }

    result = activations[0]->ActivateObject(
        IID_PPV_ARGS(&transform_));
    for (std::uint32_t index = 0; index < count; ++index) {
        activations[index]->Release();
    }
    CoTaskMemFree(activations);
    if (FAILED(result)) {
        shutdown();
        return false;
    }

    if (!configure_output_type() || !configure_input_type() ||
        !configure_low_latency()) {
        shutdown();
        return false;
    }

    return true;
}

bool MediaFoundationH264Encoder::configure_output_type() {
    Microsoft::WRL::ComPtr<IMFMediaType> type;
    if (FAILED(MFCreateMediaType(&type))) {
        return false;
    }
    if (FAILED(type->SetGUID(MF_MT_MAJOR_TYPE, MFMediaType_Video)) ||
        FAILED(type->SetGUID(MF_MT_SUBTYPE, MFVideoFormat_H264)) ||
        !set_size(type.Get(), MF_MT_FRAME_SIZE, config_.width, config_.height) ||
        !set_ratio(
            type.Get(),
            MF_MT_FRAME_RATE,
            config_.frame_rate,
            1) ||
        FAILED(type->SetUINT32(MF_MT_AVG_BITRATE, config_.bitrate_bps)) ||
        FAILED(type->SetUINT32(
            MF_MT_INTERLACE_MODE,
            MFVideoInterlace_Progressive)) ||
        FAILED(type->SetUINT32(
            MF_MT_MPEG2_PROFILE,
            eAVEncH264VProfile_Main))) {
        return false;
    }
    return SUCCEEDED(transform_->SetOutputType(0, type.Get(), 0));
}

bool MediaFoundationH264Encoder::configure_input_type() {
    Microsoft::WRL::ComPtr<IMFMediaType> type;
    if (FAILED(MFCreateMediaType(&type))) {
        return false;
    }
    if (FAILED(type->SetGUID(MF_MT_MAJOR_TYPE, MFMediaType_Video)) ||
        FAILED(type->SetGUID(MF_MT_SUBTYPE, MFVideoFormat_NV12)) ||
        !set_size(type.Get(), MF_MT_FRAME_SIZE, config_.width, config_.height) ||
        !set_ratio(
            type.Get(),
            MF_MT_FRAME_RATE,
            config_.frame_rate,
            1) ||
        FAILED(type->SetUINT32(
            MF_MT_INTERLACE_MODE,
            MFVideoInterlace_Progressive))) {
        return false;
    }
    return SUCCEEDED(transform_->SetInputType(0, type.Get(), 0));
}

bool MediaFoundationH264Encoder::configure_low_latency() {
    Microsoft::WRL::ComPtr<ICodecAPI> codec_api;
    if (FAILED(transform_.As(&codec_api))) {
        return false;
    }

    VARIANT value;
    VariantInit(&value);
    value.vt = VT_BOOL;
    value.boolVal = VARIANT_TRUE;
    const HRESULT result =
        codec_api->SetValue(&CODECAPI_AVLowLatencyMode, &value);
    VariantClear(&value);
    return SUCCEEDED(result);
}

bool MediaFoundationH264Encoder::encode(
    const std::uint8_t* nv12_data,
    std::size_t nv12_size,
    std::int64_t timestamp_100ns,
    EncodedSample& output) {
    if (!initialized() || nv12_data == nullptr || nv12_size == 0) {
        return false;
    }

    Microsoft::WRL::ComPtr<IMFMediaBuffer> input_buffer;
    if (FAILED(MFCreateMemoryBuffer(
            static_cast<DWORD>(nv12_size),
            &input_buffer))) {
        return false;
    }

    BYTE* destination = nullptr;
    DWORD max_length = 0;
    if (FAILED(input_buffer->Lock(
            &destination,
            &max_length,
            nullptr))) {
        return false;
    }
    std::memcpy(destination, nv12_data, nv12_size);
    input_buffer->Unlock();
    input_buffer->SetCurrentLength(static_cast<DWORD>(nv12_size));

    Microsoft::WRL::ComPtr<IMFSample> input_sample;
    if (FAILED(MFCreateSample(&input_sample)) ||
        FAILED(input_sample->AddBuffer(input_buffer.Get())) ||
        FAILED(input_sample->SetSampleTime(timestamp_100ns)) ||
        FAILED(input_sample->SetSampleDuration(
            10'000'000LL / config_.frame_rate))) {
        return false;
    }

    const HRESULT process_input =
        transform_->ProcessInput(0, input_sample.Get(), 0);
    if (FAILED(process_input)) {
        return false;
    }
    return drain_output(timestamp_100ns, output);
}

bool MediaFoundationH264Encoder::drain_output(
    std::int64_t timestamp_100ns,
    EncodedSample& output) {
    MFT_OUTPUT_STREAM_INFO stream_info{};
    if (FAILED(transform_->GetOutputStreamInfo(0, &stream_info))) {
        return false;
    }

    const DWORD buffer_size = std::max<DWORD>(stream_info.cbSize, 1);
    Microsoft::WRL::ComPtr<IMFMediaBuffer> output_buffer;
    if (FAILED(MFCreateMemoryBuffer(buffer_size, &output_buffer))) {
        return false;
    }

    Microsoft::WRL::ComPtr<IMFSample> output_sample;
    if (FAILED(MFCreateSample(&output_sample)) ||
        FAILED(output_sample->AddBuffer(output_buffer.Get()))) {
        return false;
    }

    MFT_OUTPUT_DATA_BUFFER data_buffer{};
    data_buffer.dwStreamID = 0;
    data_buffer.pSample = output_sample.Get();
    DWORD status = 0;
    const HRESULT process_output =
        transform_->ProcessOutput(0, 1, &data_buffer, &status);
    if (data_buffer.pEvents != nullptr) {
        data_buffer.pEvents->Release();
    }
    if (process_output == MF_E_TRANSFORM_NEED_MORE_INPUT ||
        FAILED(process_output)) {
        return false;
    }

    BYTE* bytes = nullptr;
    DWORD max_length = 0;
    DWORD current_length = 0;
    if (FAILED(output_buffer->Lock(
            &bytes,
            &max_length,
            &current_length))) {
        return false;
    }
    output.data.assign(bytes, bytes + current_length);
    output_buffer->Unlock();
    output.timestamp_100ns = timestamp_100ns;
    output.duration_100ns = 10'000'000LL / config_.frame_rate;
    return true;
}

void MediaFoundationH264Encoder::shutdown() {
    transform_.Reset();
    if (mf_started_) {
        MFShutdown();
        mf_started_ = false;
    }
    if (com_initialized_) {
        CoUninitialize();
        com_initialized_ = false;
    }
}

bool MediaFoundationH264Encoder::initialized() const noexcept {
    return transform_ != nullptr && mf_started_;
}

std::string MediaFoundationH264Encoder::implementation_name() const {
    return "Windows Media Foundation H.264 encoder";
}

}  // namespace remote_control::agent::windows::encoding

#endif

