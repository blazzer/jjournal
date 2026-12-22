// Package goldcmp compares golden files without depending on line endings.
package goldcmp

import "strings"

// Canonical replaces every CR, LF, or CRLF with a single LF.
//
// Golden comparisons are not byte-stable across checkouts: Git on Ubuntu
// leaves LF, and Git on Windows may rewrite the same file as CRLF. The
// comparison ignores line endings on purpose.
func Canonical(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\r', '\n':
			b.WriteByte('\n')
			if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// Equal reports whether a and b match after Canonical.
func Equal(a, b string) bool {
	return Canonical(a) == Canonical(b)
}
