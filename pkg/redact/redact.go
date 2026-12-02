package redact

import (
	"encoding/json"
	"regexp"
	"strings"
)

const Mask = "***"

var sensitiveKeys = []string{"password", "pin", "token", "secret", "key"}

var linePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(password|passwd|pin|token|secret|key)\s*[:=]\s*("[^"]*"|'[^']*'|\S+)`),
	regexp.MustCompile(`(?i)("?(?:password|pin|token|secret|key)"?\s*:\s*)"([^"]*)"`),
	regexp.MustCompile(`(?i)(authorization\s*:\s*(?:bearer|basic)\s+)(\S+)`),
}

func IsSensitiveKey(k string) bool {
	lower := strings.ToLower(k)
	for _, sub := range sensitiveKeys {
		if strings.Contains(lower, sub) {
			return true
		}
	}
	return false
}

func RedactAny(v any) any {
	switch tv := v.(type) {
	case map[string]any:
		return RedactMap(tv)
	case []any:
		out := make([]any, len(tv))
		for i, item := range tv {
			out[i] = RedactAny(item)
		}
		return out
	default:
		return v
	}
}

func RedactMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		if IsSensitiveKey(k) {
			out[k] = Mask
			continue
		}
		out[k] = RedactAny(v)
	}
	return out
}

func RedactJSON(raw []byte) []byte {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return []byte(RedactLine(string(raw)))
	}
	redacted := RedactAny(v)
	b, err := json.Marshal(redacted)
	if err != nil {
		return []byte(RedactLine(string(raw)))
	}
	return b
}

func RedactLine(line string) string {
	out := line
	for idx, re := range linePatterns {
		if idx == 2 {
			out = re.ReplaceAllString(out, "${1}"+Mask)
		} else {
			out = re.ReplaceAllString(out, "${1}=\""+Mask+"\"")
		}
	}
	return out
}
