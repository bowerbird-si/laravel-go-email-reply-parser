// Port of willdurand/email-reply-parser 2.10.0 (MIT). See NOTICE.

package emailreplyparser

import "strings"

func word(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// The first five PCREs use negative lookahead. Check at most 1000 bytes
// after each candidate and try the greedy five-byte prefix longest first.
func scan(s string, index int) (string, bool) {
	start := [...]string{"On", "Le", "El", "El", "Il"}[index]
	stop := [...]string{"wrote", "écrit", "escribió", "ha escrit", "scritto"}[index]
	for base := 0; base < len(s); base++ {
		if base > 0 && s[base-1] != '\n' {
			continue
		}
		for a := min(base+5, len(s)-len(start)); a >= base; a-- {
			if !strings.HasPrefix(s[a:], start) {
				continue
			}
			b := a + len(start)
			if index == 1 && b < len(s) && word(s[b]) {
				continue
			}
			end := -1
			for j := b; j <= b+1000 && j < len(s); j++ {
				if !word(s[j-1]) && strings.HasPrefix(s[j:], start) && (j+len(start) == len(s) || !word(s[j+len(start)])) {
					break
				}
				if !strings.HasPrefix(s[j:], stop) {
					continue
				}
				k := j + len(stop)
				if k < len(s) && (s[k] == ' ' || s[k] >= '\t' && s[k] <= '\r') {
					k++
				} else if (index < 2 || index == 4) && strings.HasPrefix(s[k:], "\u00a0") {
					k += 2
				}
				if k >= len(s) || s[k] != ':' {
					continue
				}
				if k+1 == len(s) || s[k+1] == '\n' {
					end = k + 1
				}
				if word(s[j-1]) != word(s[j]) {
					break
				}
			}
			if end >= 0 {
				return s[a:end], true
			}
		}
	}
	return "", false
}
