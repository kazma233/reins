package shared

import (
	"encoding/json"
	"strings"
)

// ExtractErrorMessage keeps domain error text intact and falls back only
// when no message is available.
func ExtractErrorMessage(err error, fallback string) string {
	if err == nil {
		return fallback
	}
	if msg := strings.TrimSpace(err.Error()); msg != "" {
		return msg
	}
	return fallback
}

// ExtractErrorMessageValue is useful when tests feed strings or arbitrary
// payloads through the same contract.
func ExtractErrorMessageValue(value any, fallback string) string {
	switch v := value.(type) {
	case nil:
		return fallback
	case error:
		return ExtractErrorMessage(v, fallback)
	case string:
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	case map[string]any:
		if msg, ok := v["message"].(string); ok && strings.TrimSpace(msg) != "" {
			return msg
		}
		if b, err := json.MarshalIndent(v, "", "  "); err == nil && string(b) != "{}" {
			return string(b)
		}
	}
	if s := strings.TrimSpace(strings.TrimSpace(sprint(value))); s != "" {
		return s
	}
	return fallback
}

func sprint(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return strings.TrimSpace(strings.TrimSpace(errorString(v)))
}

func errorString(v any) string {
	if e, ok := v.(error); ok {
		return e.Error()
	}
	return ""
}
