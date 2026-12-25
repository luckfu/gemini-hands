package runtime

import (
	"unicode/utf8"
)

// decodeConsoleBytes keeps valid UTF-8, including a truncated trailing rune,
// and only falls back to a legacy code-page decoder when the buffer is not
// UTF-8 aside from that incomplete tail.
func decodeConsoleBytes(raw []byte, legacy func([]byte) string) string {
	if len(raw) == 0 || utf8.Valid(raw) {
		return string(raw)
	}
	if prefix, tail, ok := splitIncompleteUTF8Tail(raw); ok {
		out := string(prefix)
		if len(tail) > 0 {
			out += "\uFFFD"
		}
		return out
	}
	if legacy == nil {
		return string(raw)
	}
	return legacy(raw)
}

func splitIncompleteUTF8Tail(raw []byte) (prefix, tail []byte, ok bool) {
	if len(raw) == 0 || utf8.Valid(raw) {
		return raw, nil, true
	}
	maxTail := 3
	if len(raw) < maxTail {
		maxTail = len(raw)
	}
	for n := 1; n <= maxTail; n++ {
		tail = raw[len(raw)-n:]
		prefix = raw[:len(raw)-n]
		if !utf8.Valid(prefix) {
			continue
		}
		if incompleteUTF8Prefix(tail) {
			return prefix, tail, true
		}
	}
	return nil, nil, false
}

func incompleteUTF8Prefix(tail []byte) bool {
	if len(tail) == 0 || utf8.Valid(tail) || utf8.FullRune(tail) {
		return false
	}
	// FullRune is false only when tail is a truncated prefix of a multi-byte rune.
	return true
}
