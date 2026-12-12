package emelagen

import (
	"fmt"
	"strings"
)

// String is s as a string literal on one line ([lex.literal]). `"`, `\`, a line feed, a tab
// and a carriage return are escaped, `#{` is written `\#{` so that it is not an interpolation,
// and any other control character is written `\u{...}`.
func String(s string) string {
	return `"` + escape(s) + `"`
}

// Multiline is text as a multi-line string literal (`"""`), each line after indent, which is
// also the indentation of the closing `"""`. Spaces and tabs at the end of a line are dropped,
// and an empty line is left empty. Text without a line feed is written as String.
func Multiline(text, indent string) string {
	if !strings.Contains(text, "\n") {
		return String(text)
	}
	var b strings.Builder
	b.WriteString("\"\"\"\n")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line != "" {
			b.WriteString(indent + escape(line))
		}
		b.WriteString("\n")
	}
	b.WriteString(indent + `"""`)
	return b.String()
}

func escape(s string) string {
	var b strings.Builder
	for i, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '#' && strings.HasPrefix(s[i+1:], "{"):
			b.WriteString(`\#`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u{%x}`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
