//go:build windows

package runtime

import (
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestShellCommandPreservesDoubleQuotes(t *testing.T) {
	cmd := shellCommand(`echo "hello world" && echo "second arg"`)
	setSysProcAttr(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cmd failed: %v, out=%q", err, string(out))
	}
	got := string(out)
	if !strings.Contains(got, `"hello world"`) || !strings.Contains(got, `"second arg"`) {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestShellCommandQuotedEdges(t *testing.T) {
	cases := []string{
		`echo "a b"`,
		`"cmd.exe" /C "echo nested"`,
		`echo start"`,
	}
	for _, line := range cases {
		cmd := shellCommand(line)
		if cmd.SysProcAttr == nil || cmd.SysProcAttr.CmdLine == "" {
			t.Fatalf("missing CmdLine for %q", line)
		}
		if !strings.Contains(cmd.SysProcAttr.CmdLine, ` /S /C "`) {
			t.Fatalf("CmdLine %q", cmd.SysProcAttr.CmdLine)
		}
	}
	cmd := shellCommand(`echo "a b"`)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("echo quoted failed: %v out=%q cmdline=%q", err, out, cmd.SysProcAttr.CmdLine)
	}
	if !strings.Contains(string(out), "a b") {
		t.Fatalf("quoted echo output %q", out)
	}
}

func TestDecodeConsoleOutputUTF8AndNonUTF8(t *testing.T) {
	utf8In := []byte("你好 Gemini Hands")
	if got := decodeConsoleOutput(utf8In); got != "你好 Gemini Hands" {
		t.Fatalf("UTF-8 passthrough failed: got %q", got)
	}
	truncated := []byte("你好")
	truncated = truncated[:len(truncated)-1]
	got := decodeConsoleOutput(truncated)
	if !utf8.ValidString(got) {
		t.Fatalf("truncated UTF-8 decode produced invalid string %q", got)
	}
	if !strings.HasPrefix(got, "你") {
		t.Fatalf("truncated UTF-8 lost valid prefix: %q", got)
	}

	gbkBytes := []byte{0xD6, 0xD0, 0xCE, 0xC4}
	got = formatOutput(gbkBytes)
	if got == "" {
		t.Fatal("formatOutput returned empty string for non-UTF-8 input")
	}
}

func TestUTF16DecodeKeepsNUL(t *testing.T) {
	encoded := utf16.Encode([]rune{'A', 0, 'B'})
	got := string(utf16.Decode(encoded))
	if got != "A\x00B" {
		t.Fatalf("NUL truncated: %q", got)
	}
}
