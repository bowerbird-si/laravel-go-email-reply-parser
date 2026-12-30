// Port of willdurand/email-reply-parser 2.10.0 (MIT). See NOTICE.

package emailreplyparser

import "strings"

func word(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// A closing is one "wrote:" that can end a header or stop the search.
type closing struct {
	at    int  // where the verb starts
	end   int  // after the colon when the line ends there, else 0
	word  bool // starts at a word boundary, which stops the search
	start int  // the last separate start word before at, or -1
}

// closings lists the closings in reading order, so scan visits each part of the body once.
func closings(s, start, stop string, space bool) []closing {
	var out []closing
	last, from := -1, 0
	for j := 0; ; j++ {
		n := strings.Index(s[j:], stop)
		if n < 0 {
			return out
		}
		j += n
		k := j + len(stop)
		if k < len(s) && (s[k] == ' ' || s[k] >= '\t' && s[k] <= '\r') {
			k++
		} else if space && strings.HasPrefix(s[k:], "\u00a0") {
			k += 2
		}
		if j == 0 || k >= len(s) || s[k] != ':' {
			continue
		}
		c := closing{at: j, word: word(s[j-1]) != word(s[j])}
		if k+1 == len(s) || s[k+1] == '\n' {
			c.end = k + 1
		}
		if c.end == 0 && !c.word {
			continue
		}
		for {
			n := strings.Index(s[from:j], start)
			if n < 0 {
				from = max(from, j-len(start)+1)
				break
			}
			i := from + n
			if (i == 0 || !word(s[i-1])) && !word(s[i+len(start)]) {
				last = i
			}
			from = i + 1
		}
		c.start = last
		out = append(out, c)
	}
}

// The first five PCREs use negative lookahead. Check at most 1000 bytes
// after each candidate and try the greedy five-byte prefix longest first.
func scan(s string, index int) (string, bool) {
	start := [...]string{"On", "Le", "El", "El", "Il"}[index]
	stop := [...]string{"wrote", "écrit", "escribió", "ha escrit", "scritto"}[index]
	ends := closings(s, start, stop, index < 2 || index == 4)
	for base := 0; base < len(s) && len(ends) > 0; base++ {
		if base > 0 && s[base-1] != '\n' {
			continue
		}
		for len(ends) > 0 && ends[0].at < base+len(start) {
			ends = ends[1:]
		}
		for a := min(base+5, len(s)-len(start)); a >= base; a-- {
			if !strings.HasPrefix(s[a:], start) {
				continue
			}
			b := a + len(start)
			if index == 1 && b < len(s) && word(s[b]) {
				continue
			}
			end := 0
			for _, c := range ends {
				if c.at < b {
					continue
				}
				if c.at > b+1000 || c.start >= b {
					break
				}
				if c.end > 0 {
					end = c.end
				}
				if c.word {
					break
				}
			}
			if end > 0 {
				return s[a:end], true
			}
		}
	}
	return "", false
}
