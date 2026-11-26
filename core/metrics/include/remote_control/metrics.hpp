#pragma once

#include <cstdint>

namespace remote_control::metrics {

struct MetricsSnapshot {
    std::uint64_t capture_fps;
    std::uint64_t encode_fps;
    std::uint64_t send_fps;
    std::uint64_t receive_fps;
    std::uint64_t decode_fps;
    std::uint64_t present_fps;
    double bitrate_bps;
    double packet_loss_rate;
    double rtt_ms;
    double encode_queue_ms;
    double decode_queue_ms;
    double input_to_present_ms;
    std::uint64_t reconnect_count;
    std::uint64_t relay_bytes;
};

class MetricsAccumulator {
public:
    void record_capture();
    void record_encode();
    void record_send();
    void record_receive();
    void record_decode();
    void record_present();
    void record_input_to_present(double milliseconds);
    MetricsSnapshot snapshot() const;

private:
    MetricsSnapshot values_{};
    double input_latency_sum_ms_ = 0.0;
    std::uint64_t input_latency_samples_ = 0;
};

}  // namespace remote_control::metrics

