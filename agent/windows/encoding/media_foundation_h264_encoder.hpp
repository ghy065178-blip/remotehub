#pragma once

#ifdef _WIN32

#include <mfapi.h>
#include <mfidl.h>
#include <mftransform.h>
#include <wrl/client.h>

#include <cstdint>
#include <string>
#include <vector>

namespace remote_control::agent::windows::encoding {

struct EncoderConfig {
    std::uint32_t width;
    std::uint32_t height;
    std::uint32_t frame_rate;
    std::uint32_t bitrate_bps;
};

struct EncodedSample {
    std::vector<std::uint8_t> data;
    std::int64_t timestamp_100ns;
    std::int64_t duration_100ns;
};

class MediaFoundationH264Encoder {
public:
    MediaFoundationH264Encoder() = default;
    ~MediaFoundationH264Encoder();

    MediaFoundationH264Encoder(const MediaFoundationH264Encoder&) = delete;
    MediaFoundationH264Encoder& operator=(
        const MediaFoundationH264Encoder&) = delete;

    bool initialize(const EncoderConfig& config);
    bool encode(
        const std::uint8_t* nv12_data,
        std::size_t nv12_size,
        std::int64_t timestamp_100ns,
        EncodedSample& output);
    void shutdown();
    bool initialized() const noexcept;
    std::string implementation_name() const;

private:
    bool configure_output_type();
    bool configure_input_type();
    bool configure_low_latency();
    bool drain_output(
        std::int64_t timestamp_100ns,
        EncodedSample& output);

    EncoderConfig config_{};
    bool mf_started_ = false;
    bool com_initialized_ = false;
    Microsoft::WRL::ComPtr<IMFTransform> transform_;
};

}  // namespace remote_control::agent::windows::encoding

#endif

