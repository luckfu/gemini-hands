package runtime

import (
	"testing"
	"unicode/utf8"
)

func TestDecodeConsoleBytesKeepsUTF8AndTruncatedTail(t *testing.T) {
	legacy := func(raw []byte) string { return "LEGACY:" + string(raw) }

	if got := decodeConsoleBytes([]byte("你好 Gemini"), legacy); got != "你好 Gemini" {
		t.Fatalf("utf8 passthrough %q", got)
	}

	full := []byte("你好")
	truncated := full[:len(full)-1]
	if utf8.Valid(truncated) {
		t.Fatal("fixture should be truncated UTF-8")
	}
	got := decodeConsoleBytes(truncated, legacy)
	if got == "LEGACY:"+string(truncated) {
		t.Fatalf("truncated UTF-8 was re-decoded as legacy: %q", got)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("result is not valid UTF-8: %q", got)
	}
	if got[:len("你")] != "你" {
		t.Fatalf("valid prefix lost: %q", got)
	}

	gbk := []byte{0xD6, 0xD0, 0xCE, 0xC4}
	if utf8.Valid(gbk) {
		t.Fatal("GBK fixture unexpectedly valid UTF-8")
	}
	if got := decodeConsoleBytes(gbk, legacy); got != "LEGACY:"+string(gbk) {
		t.Fatalf("invalid UTF-8 should use legacy decoder, got %q", got)
	}
}

func TestSplitIncompleteUTF8Tail(t *testing.T) {
	raw := append([]byte("ok"), 0xE4, 0xBD) // truncated 你
	prefix, tail, ok := splitIncompleteUTF8Tail(raw)
	if !ok {
		t.Fatal("expected truncated tail")
	}
	if string(prefix) != "ok" {
		t.Fatalf("prefix %q", prefix)
	}
	if len(tail) != 2 {
		t.Fatalf("tail %v", tail)
	}
}
