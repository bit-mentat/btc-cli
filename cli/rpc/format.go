package rpc

import (
	"bytes"
	"encoding/json"
)

// Format renders a raw result for a terminal.
//
// Branching on the first byte rather than on whether Unmarshal-into-string
// succeeds, because json.Unmarshal([]byte("null"), &s) returns nil error and
// leaves s empty -- so a null result would silently print a blank line.
func Format(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return ""
	}

	switch trimmed[0] {
	case '"':
		// Decode so \n escapes become real newlines. This is what makes
		// `help` print as many lines instead of one long escaped string.
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return s
		}
		return string(trimmed)

	case '{', '[':
		// Indent reformats structure only, so numeric literals survive
		// byte-for-byte: 0.00000100 stays 0.00000100.
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, trimmed, "", "  "); err == nil {
			return pretty.String()
		}
		return string(trimmed)

	default:
		// numbers, true, false, null
		return string(trimmed)
	}
}
