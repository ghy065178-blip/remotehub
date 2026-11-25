# 性能口径

## 带宽定义

规划中的“30M”统一解释为 30 Mbps。如果未来改用 30 MB/s，网络和中继成本需要按约 8 倍重新估算。

“原画”定义为源分辨率、高画质和可接受的文字清晰度。无压缩原始像素流不属于 30 Mbps 承诺。

## 高刷前提

144 Hz 只在源显示器、采集 API、编码器、网络、解码器和目标显示器共同满足条件时成立。高刷验收需要记录硬件、驱动、操作系统、编码器和网络条件。

第一版建议在两端支持 144 Hz、同一局域网、码率 30 Mbps、连续运行 60 秒的条件下记录：

- 平均显示帧率达到 135 fps
- P95 帧间隔不高于 9 ms
- 输入到显示延迟小于 40 ms
- 丢帧率和各链路帧率可追溯

## 指标字段

    capture_fps
    encode_fps
    send_fps
    receive_fps
    decode_fps
    present_fps
    bitrate_bps
    packet_loss_rate
    rtt_ms
    encode_queue_ms
    decode_queue_ms
    input_to_present_ms
    reconnect_count
    relay_bytes

## Phase 0 限制

Phase 0 不采集以上运行时指标，只冻结字段名、单位和记录要求。任何性能数字都不能由协议单元测试或文档检查推导。

