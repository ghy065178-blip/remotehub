#include "remote_control/metrics.hpp"

namespace remote_control::metrics {

void MetricsAccumulator::record_capture() {
    ++values_.capture_fps;
}

void MetricsAccumulator::record_encode() {
    ++values_.encode_fps;
}

void MetricsAccumulator::record_send() {
    ++values_.send_fps;
}

void MetricsAccumulator::record_receive() {
    ++values_.receive_fps;
}

void MetricsAccumulator::record_decode() {
    ++values_.decode_fps;
}

void MetricsAccumulator::record_present() {
    ++values_.present_fps;
}

void MetricsAccumulator::record_input_to_present(double milliseconds) {
    if (milliseconds < 0.0) {
        return;
    }
    input_latency_sum_ms_ += milliseconds;
    ++input_latency_samples_;
}

MetricsSnapshot MetricsAccumulator::snapshot() const {
    MetricsSnapshot result = values_;
    if (input_latency_samples_ != 0) {
        result.input_to_present_ms =
            input_latency_sum_ms_ / static_cast<double>(input_latency_samples_);
    }
    return result;
}

}  // namespace remote_control::metrics

