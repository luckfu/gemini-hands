package runtime

import (
	"strings"
	"testing"
)

func TestWindowsShellCmdLineQuoting(t *testing.T) {
	cases := []struct {
		shell string
		line  string
		want  string
	}{
		{`cmd.exe`, `echo hello`, `"cmd.exe" /S /C "echo hello"`},
		{`cmd.exe`, `echo "a b"`, `"cmd.exe" /S /C "echo "a b""`},
		{`cmd.exe`, `"C:\Program Files\app.exe" --flag`, `"cmd.exe" /S /C ""C:\Program Files\app.exe" --flag"`},
		{`cmd.exe`, `"hello world"`, `"cmd.exe" /S /C ""hello world""`},
		{`cmd.exe`, `echo hello"`, `"cmd.exe" /S /C "echo hello""`},
		{`C:\Windows\System32\cmd.exe`, `dir`, `"C:\Windows\System32\cmd.exe" /S /C "dir"`},
		{`C:\Program Files\cmd.exe`, `echo hi`, `"C:\Program Files\cmd.exe" /S /C "echo hi"`},
	}
	for _, tc := range cases {
		got := windowsShellCmdLine(tc.shell, tc.line)
		if got != tc.want {
			t.Fatalf("shell=%q line=%q\n got %s\nwant %s", tc.shell, tc.line, got, tc.want)
		}
		if !strings.HasPrefix(got, `"`) || !strings.Contains(got, ` /S /C "`) || !strings.HasSuffix(got, `"`) {
			t.Fatalf("CmdLine missing /S /C wrapping: %s", got)
		}
	}
}

func TestWindowsQuoteArgEscapesEmbeddedQuotes(t *testing.T) {
	got := windowsQuoteArg(`C:\Program Files\app "x".exe`)
	if !strings.HasPrefix(got, `"`) || !strings.HasSuffix(got, `"`) {
		t.Fatalf("quoted arg %q", got)
	}
	if !strings.Contains(got, `\"`) {
		t.Fatalf("expected escaped quote in %q", got)
	}
}
