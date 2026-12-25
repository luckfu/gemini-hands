package runtime

import "strings"

// windowsShellCmdLine builds a cmd.exe command line that survives /S /C quote
// stripping. cmd.exe /S strips the first and last quote of the command string
// and leaves the rest unchanged, so the user command is always wrapped even
// when it already starts or ends with a double quote.
func windowsShellCmdLine(shell, line string) string {
	return windowsQuoteArg(shell) + ` /S /C "` + line + `"`
}

// windowsQuoteArg quotes one CommandLineToArgvW argument for the executable path.
func windowsQuoteArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"") {
		return `"` + s + `"`
	}
	var b strings.Builder
	b.WriteByte('"')
	backslashes := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			backslashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, backslashes*2+1))
			b.WriteByte('"')
			backslashes = 0
			continue
		default:
			if backslashes > 0 {
				b.WriteString(strings.Repeat(`\`, backslashes))
				backslashes = 0
			}
			b.WriteByte(c)
			continue
		}
	}
	if backslashes > 0 {
		b.WriteString(strings.Repeat(`\`, backslashes*2))
	}
	b.WriteByte('"')
	return b.String()
}
