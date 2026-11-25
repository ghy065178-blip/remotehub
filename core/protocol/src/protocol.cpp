#include "remote_control/protocol.hpp"

#include <array>
#include <cctype>
#include <cmath>
#include <cstdint>
#include <iomanip>
#include <limits>
#include <map>
#include <sstream>
#include <string>
#include <string_view>
#include <utility>

namespace remote_control::protocol {
namespace {

struct RawValue {
    bool is_string;
    std::string text;
};

class JsonObjectParser {
public:
    explicit JsonObjectParser(std::string_view input) : input_(input) {}

    std::optional<std::map<std::string, RawValue>> parse() {
        skip_whitespace();
        if (!consume('{')) {
            return std::nullopt;
        }

        std::map<std::string, RawValue> fields;
        skip_whitespace();
        if (consume('}')) {
            skip_whitespace();
            return position_ == input_.size() ? std::optional(fields) : std::nullopt;
        }

        while (true) {
            skip_whitespace();
            const auto key = parse_string();
            if (!key.has_value() || !is_known_field(*key)) {
                return std::nullopt;
            }

            skip_whitespace();
            if (!consume(':')) {
                return std::nullopt;
            }

            skip_whitespace();
            const auto value = parse_value();
            if (!value.has_value() || fields.contains(*key)) {
                return std::nullopt;
            }
            fields.emplace(*key, *value);

            skip_whitespace();
            if (consume('}')) {
                break;
            }
            if (!consume(',')) {
                return std::nullopt;
            }
        }

        skip_whitespace();
        if (position_ != input_.size()) {
            return std::nullopt;
        }
        return fields;
    }

private:
    static bool is_known_field(std::string_view key) {
        static constexpr std::array<std::string_view, 12> names = {
            "session_id",
            "sequence",
            "timestamp_monotonic_ms",
            "display_id",
            "event_type",
            "normalized_x",
            "normalized_y",
            "pointer_id",
            "button_or_key_code",
            "modifiers",
            "orientation",
            "capability_token",
        };
        for (const auto name : names) {
            if (key == name) {
                return true;
            }
        }
        return false;
    }

    void skip_whitespace() {
        while (position_ < input_.size() &&
               std::isspace(static_cast<unsigned char>(input_[position_]))) {
            ++position_;
        }
    }

    bool consume(char expected) {
        if (position_ < input_.size() && input_[position_] == expected) {
            ++position_;
            return true;
        }
        return false;
    }

    std::optional<std::string> parse_string() {
        if (!consume('"')) {
            return std::nullopt;
        }

        std::string result;
        while (position_ < input_.size()) {
            const char current = input_[position_++];
            if (current == '"') {
                return result;
            }
            if (static_cast<unsigned char>(current) < 0x20) {
                return std::nullopt;
            }
            if (current != '\\') {
                result.push_back(current);
                continue;
            }

            if (position_ >= input_.size()) {
                return std::nullopt;
            }
            const char escaped = input_[position_++];
            switch (escaped) {
            case '"':
            case '\\':
            case '/':
                result.push_back(escaped);
                break;
            case 'b':
                result.push_back('\b');
                break;
            case 'f':
                result.push_back('\f');
                break;
            case 'n':
                result.push_back('\n');
                break;
            case 'r':
                result.push_back('\r');
                break;
            case 't':
                result.push_back('\t');
                break;
            case 'u': {
                if (position_ + 4 > input_.size()) {
                    return std::nullopt;
                }
                unsigned value = 0;
                for (int index = 0; index < 4; ++index) {
                    const unsigned char digit =
                        static_cast<unsigned char>(input_[position_++]);
                    value <<= 4;
                    if (digit >= '0' && digit <= '9') {
                        value += digit - '0';
                    } else if (digit >= 'a' && digit <= 'f') {
                        value += digit - 'a' + 10;
                    } else if (digit >= 'A' && digit <= 'F') {
                        value += digit - 'A' + 10;
                    } else {
                        return std::nullopt;
                    }
                }
                if (value > 0x7f) {
                    return std::nullopt;
                }
                result.push_back(static_cast<char>(value));
                break;
            }
            default:
                return std::nullopt;
            }
        }
        return std::nullopt;
    }

    std::optional<RawValue> parse_value() {
        if (position_ >= input_.size()) {
            return std::nullopt;
        }
        if (input_[position_] == '"') {
            const auto parsed = parse_string();
            return parsed.has_value() ? std::optional(RawValue{true, *parsed})
                                      : std::nullopt;
        }

        const std::size_t start = position_;
        while (position_ < input_.size() && input_[position_] != ',' &&
               input_[position_] != '}') {
            ++position_;
        }
        std::size_t end = position_;
        while (end > start &&
               std::isspace(static_cast<unsigned char>(input_[end - 1]))) {
            --end;
        }
        if (start == end) {
            return std::nullopt;
        }
        return RawValue{false, std::string(input_.substr(start, end - start))};
    }

    std::string_view input_;
    std::size_t position_ = 0;
};

std::string escape_string(std::string_view value) {
    std::ostringstream output;
    for (const unsigned char character : value) {
        switch (character) {
        case '"':
            output << "\\\"";
            break;
        case '\\':
            output << "\\\\";
            break;
        case '\b':
            output << "\\b";
            break;
        case '\f':
            output << "\\f";
            break;
        case '\n':
            output << "\\n";
            break;
        case '\r':
            output << "\\r";
            break;
        case '\t':
            output << "\\t";
            break;
        default:
            if (character < 0x20) {
                output << "\\u00"
                       << std::hex << std::setw(2) << std::setfill('0')
                       << static_cast<int>(character) << std::dec
                       << std::setfill(' ');
            } else {
                output << static_cast<char>(character);
            }
            break;
        }
    }
    return output.str();
}

std::optional<std::string> event_type_name(EventType type) {
    switch (type) {
    case EventType::PointerMove:
        return "pointer_move";
    case EventType::PointerButton:
        return "pointer_button";
    case EventType::Wheel:
        return "wheel";
    case EventType::KeyDown:
        return "key_down";
    case EventType::KeyUp:
        return "key_up";
    case EventType::TouchStart:
        return "touch_start";
    case EventType::TouchMove:
        return "touch_move";
    case EventType::TouchEnd:
        return "touch_end";
    }
    return std::nullopt;
}

std::optional<EventType> event_type_from_name(std::string_view name) {
    static constexpr std::array<std::pair<std::string_view, EventType>, 8> values = {{
        {"pointer_move", EventType::PointerMove},
        {"pointer_button", EventType::PointerButton},
        {"wheel", EventType::Wheel},
        {"key_down", EventType::KeyDown},
        {"key_up", EventType::KeyUp},
        {"touch_start", EventType::TouchStart},
        {"touch_move", EventType::TouchMove},
        {"touch_end", EventType::TouchEnd},
    }};
    for (const auto& [candidate, type] : values) {
        if (candidate == name) {
            return type;
        }
    }
    return std::nullopt;
}

std::optional<std::string> orientation_name(Orientation orientation) {
    switch (orientation) {
    case Orientation::Deg0:
        return "deg0";
    case Orientation::Deg90:
        return "deg90";
    case Orientation::Deg180:
        return "deg180";
    case Orientation::Deg270:
        return "deg270";
    }
    return std::nullopt;
}

std::optional<Orientation> orientation_from_name(std::string_view name) {
    static constexpr std::array<std::pair<std::string_view, Orientation>, 4> values = {{
        {"deg0", Orientation::Deg0},
        {"deg90", Orientation::Deg90},
        {"deg180", Orientation::Deg180},
        {"deg270", Orientation::Deg270},
    }};
    for (const auto& [candidate, orientation] : values) {
        if (candidate == name) {
            return orientation;
        }
    }
    return std::nullopt;
}

const RawValue* find_field(
    const std::map<std::string, RawValue>& fields,
    std::string_view name) {
    const auto iterator = fields.find(std::string(name));
    return iterator == fields.end() ? nullptr : &iterator->second;
}

std::optional<std::string> get_string(
    const std::map<std::string, RawValue>& fields,
    std::string_view name) {
    const RawValue* value = find_field(fields, name);
    if (value == nullptr || !value->is_string) {
        return std::nullopt;
    }
    return value->text;
}

std::optional<std::uint64_t> get_uint64(
    const std::map<std::string, RawValue>& fields,
    std::string_view name) {
    const RawValue* value = find_field(fields, name);
    if (value == nullptr || value->is_string || value->text.empty() ||
        value->text.front() == '-') {
        return std::nullopt;
    }
    for (const char character : value->text) {
        if (character < '0' || character > '9') {
            return std::nullopt;
        }
    }
    try {
        std::size_t consumed = 0;
        const auto parsed = std::stoull(value->text, &consumed, 10);
        if (consumed != value->text.size()) {
            return std::nullopt;
        }
        return static_cast<std::uint64_t>(parsed);
    } catch (...) {
        return std::nullopt;
    }
}

std::optional<std::int32_t> get_int32(
    const std::map<std::string, RawValue>& fields,
    std::string_view name) {
    const RawValue* value = find_field(fields, name);
    if (value == nullptr || value->is_string || value->text.empty()) {
        return std::nullopt;
    }
    const std::size_t start = value->text.front() == '-' ? 1 : 0;
    if (start == value->text.size()) {
        return std::nullopt;
    }
    for (std::size_t index = start; index < value->text.size(); ++index) {
        const char character = value->text[index];
        if (character < '0' || character > '9') {
            return std::nullopt;
        }
    }
    try {
        std::size_t consumed = 0;
        const auto parsed = std::stoll(value->text, &consumed, 10);
        if (consumed != value->text.size() ||
            parsed < std::numeric_limits<std::int32_t>::min() ||
            parsed > std::numeric_limits<std::int32_t>::max()) {
            return std::nullopt;
        }
        return static_cast<std::int32_t>(parsed);
    } catch (...) {
        return std::nullopt;
    }
}

std::optional<double> get_double(
    const std::map<std::string, RawValue>& fields,
    std::string_view name) {
    const RawValue* value = find_field(fields, name);
    if (value == nullptr || value->is_string || value->text.empty()) {
        return std::nullopt;
    }
    try {
        std::size_t consumed = 0;
        const double parsed = std::stod(value->text, &consumed);
        if (consumed != value->text.size() || !std::isfinite(parsed)) {
            return std::nullopt;
        }
        return parsed;
    } catch (...) {
        return std::nullopt;
    }
}

}  // namespace

std::string encode_input_event(const InputEvent& event) {
    const auto type = event_type_name(event.event_type).value_or("unknown");
    const auto orientation = orientation_name(event.orientation).value_or("unknown");

    std::ostringstream output;
    output << std::setprecision(17);
    output << "{"
           << "\"session_id\":\"" << escape_string(event.session_id) << "\","
           << "\"sequence\":" << event.sequence << ","
           << "\"timestamp_monotonic_ms\":" << event.timestamp_monotonic_ms << ","
           << "\"display_id\":\"" << escape_string(event.display_id) << "\","
           << "\"event_type\":\"" << type << "\","
           << "\"normalized_x\":" << event.normalized_x << ","
           << "\"normalized_y\":" << event.normalized_y << ","
           << "\"pointer_id\":" << event.pointer_id << ","
           << "\"button_or_key_code\":" << event.button_or_key_code << ","
           << "\"modifiers\":" << event.modifiers << ","
           << "\"orientation\":\"" << orientation << "\","
           << "\"capability_token\":\"" << escape_string(event.capability_token) << "\""
           << "}";
    return output.str();
}

std::optional<InputEvent> decode_input_event(std::string_view json) {
    const auto fields = JsonObjectParser(json).parse();
    if (!fields.has_value() || fields->size() != 12) {
        return std::nullopt;
    }

    const auto session_id = get_string(*fields, "session_id");
    const auto sequence = get_uint64(*fields, "sequence");
    const auto timestamp = get_uint64(*fields, "timestamp_monotonic_ms");
    const auto display_id = get_string(*fields, "display_id");
    const auto event_type_name_value = get_string(*fields, "event_type");
    const auto normalized_x = get_double(*fields, "normalized_x");
    const auto normalized_y = get_double(*fields, "normalized_y");
    const auto pointer_id = get_uint64(*fields, "pointer_id");
    const auto button_or_key_code = get_int32(*fields, "button_or_key_code");
    const auto modifiers = get_uint64(*fields, "modifiers");
    const auto orientation_name_value = get_string(*fields, "orientation");
    const auto capability_token = get_string(*fields, "capability_token");

    if (!session_id.has_value() || !sequence.has_value() ||
        !timestamp.has_value() || !display_id.has_value() ||
        !event_type_name_value.has_value() || !normalized_x.has_value() ||
        !normalized_y.has_value() || !pointer_id.has_value() ||
        !button_or_key_code.has_value() || !modifiers.has_value() ||
        !orientation_name_value.has_value() || !capability_token.has_value() ||
        *pointer_id > std::numeric_limits<std::uint32_t>::max() ||
        *modifiers > std::numeric_limits<std::uint32_t>::max()) {
        return std::nullopt;
    }

    const auto event_type = event_type_from_name(*event_type_name_value);
    const auto orientation = orientation_from_name(*orientation_name_value);
    if (!event_type.has_value() || !orientation.has_value()) {
        return std::nullopt;
    }

    InputEvent event{
        *session_id,
        *sequence,
        *timestamp,
        *display_id,
        *event_type,
        *normalized_x,
        *normalized_y,
        static_cast<std::uint32_t>(*pointer_id),
        *button_or_key_code,
        static_cast<std::uint32_t>(*modifiers),
        *orientation,
        *capability_token,
    };
    return validate_input_event(event, event.timestamp_monotonic_ms).has_value()
               ? std::nullopt
               : std::optional(event);
}

std::optional<std::string> validate_input_event(
    const InputEvent& event,
    std::uint64_t now_ms) {
    if (event.session_id.empty()) {
        return "invalid_session";
    }
    if (event.sequence == 0) {
        return "invalid_sequence";
    }
    if (event.timestamp_monotonic_ms > now_ms &&
        event.timestamp_monotonic_ms - now_ms > 1000) {
        return "expired_timestamp";
    }
    if (event.display_id.empty()) {
        return "invalid_display";
    }
    if (event.normalized_x < 0.0 || event.normalized_x > 1.0 ||
        event.normalized_y < 0.0 || event.normalized_y > 1.0) {
        return "invalid_coordinate";
    }
    if (event.capability_token.empty()) {
        return "missing_capability";
    }
    if (!event_type_name(event.event_type).has_value()) {
        return "invalid_event_type";
    }
    if (!orientation_name(event.orientation).has_value()) {
        return "invalid_orientation";
    }
    return std::nullopt;
}

bool can_transition(SessionState from, SessionState to) {
    switch (from) {
    case SessionState::New:
        return to == SessionState::Pairing;
    case SessionState::Pairing:
        return to == SessionState::AwaitingTargetConfirmation;
    case SessionState::AwaitingTargetConfirmation:
        return to == SessionState::Active;
    case SessionState::Active:
        return to == SessionState::Ending;
    case SessionState::Ending:
        return to == SessionState::Ended;
    case SessionState::Ended:
        return false;
    }
    return false;
}

}  // namespace remote_control::protocol

