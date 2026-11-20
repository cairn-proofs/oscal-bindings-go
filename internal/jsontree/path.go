package jsontree

import (
	"strconv"
	"strings"
)

// String gives the RFC 9535 Normalized Path of the location [JTR-004]. The empty location is "$".
func (p Path) String() string {
	var b strings.Builder
	b.WriteByte('$')
	for _, s := range p {
		b.WriteByte('[')
		if s.IsIndex {
			b.WriteString(strconv.Itoa(s.Index))
		} else {
			writeName(&b, s.Name)
		}
		b.WriteByte(']')
	}
	return b.String()
}

const hexDigits = "0123456789abcdef"

// writeName writes a member name in single quotes with the escapes of [JTR-003].
func writeName(b *strings.Builder, name string) {
	b.WriteByte('\'')
	for _, r := range name {
		switch {
		case r == '\'':
			b.WriteString(`\'`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hexDigits[r>>4])
			b.WriteByte(hexDigits[r&0xf])
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')
}
