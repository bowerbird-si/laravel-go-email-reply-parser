// Port of willdurand/email-reply-parser 2.10.0 (MIT). See NOTICE.

package emailreplyparser

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// Fragment holds the content and flags returned by PHP's Fragment getters.
type Fragment struct {
	Content                   string
	Hidden, Signature, Quoted bool
}

// String returns the unmodified fragment content.
func (f Fragment) String() string { return f.Content }

// IsEmpty ignores only newlines, as Fragment::isEmpty does.
func (f Fragment) IsEmpty() bool { return strings.Trim(f.Content, "\n") == "" }

// Email holds the fragments in reading order, including hidden ones.
type Email struct{ Fragments []Fragment }

const trim = " \t\r\n\x00\v"

// VisibleText joins the visible fragments like Email::getVisibleText.
func (e Email) VisibleText() string {
	var b strings.Builder
	seen := false
	for _, f := range e.Fragments {
		if !f.Hidden {
			if seen {
				b.WriteByte('\n')
			}
			b.WriteString(f.Content)
			seen = true
		}
	}
	return strings.TrimRight(b.String(), trim)
}

// FragmentDTO exposes the same lines and flags as PHP before createEmail.
type FragmentDTO struct {
	Lines                     []string
	Hidden, Signature, Quoted bool
}

// Build converts a DTO to a Fragment, removing just one initial newline.
func (d FragmentDTO) Build() Fragment {
	return Fragment{strings.TrimPrefix(strings.Join(d.Lines, "\n"), "\n"), d.Hidden, d.Signature, d.Quoted}
}

// Parser is a reusable EmailParser. Configure it before concurrent use.
type Parser struct {
	rules     []rule
	signature *regexp.Regexp
	source    string
	// Builder replaces createEmail. For example, edit the lines and call Build on each DTO.
	Builder func([]FragmentDTO) Email
}

type rule struct {
	source         string
	re             *regexp.Regexp
	scanner        int
	unicode, bytes bool
}

var defaults = sync.OnceValue(func() Parser {
	p := Parser{signature: regexp.MustCompile(signatureNative), source: signatureSource}
	for i, h := range headers {
		r := rule{source: h.source, unicode: h.unicode, bytes: !h.unicode}
		if i < 5 {
			r.scanner = i + 1
		} else {
			r.re = regexp.MustCompile(h.pattern)
		}
		p.rules = append(p.rules, r)
	}
	return p
})

// NewParser returns an EmailParser with PHP's default patterns.
func NewParser() *Parser { p := defaults(); return &p }

// QuoteHeadersRegex returns a copy of the active patterns in folding order.
func (p *Parser) QuoteHeadersRegex() []string {
	if p.rules == nil {
		return NewParser().QuoteHeadersRegex()
	}
	out := make([]string, len(p.rules))
	for i, r := range p.rules {
		out[i] = r.source
	}
	return out
}

// SetQuoteHeadersRegex replaces the list atomically. Use Go syntax with a first capture for folding.
func (p *Parser) SetQuoteHeadersRegex(patterns []string) error {
	rules := make([]rule, 0, len(patterns))
next:
	for _, s := range patterns {
		for _, r := range defaults().rules {
			if r.source == s {
				rules = append(rules, r)
				continue next
			}
		}
		re, err := regexp.Compile(s)
		if err != nil {
			return err
		}
		rules = append(rules, rule{source: s, re: re})
	}
	p.rules = rules
	return nil
}

// SignatureRegex returns the active signature expression.
func (p *Parser) SignatureRegex() string {
	if p.signature == nil {
		return signatureSource
	}
	return p.source
}

// SetSignatureRegex accepts a Go expression such as ^END$ or the original default.
func (p *Parser) SetSignatureRegex(s string) error {
	native := s
	if s == signatureSource {
		native = signatureNative
	}
	re, err := regexp.Compile(native)
	if err != nil {
		return err
	}
	p.signature = re
	p.source = s
	return nil
}

// Read is EmailReplyParser::read for a decoded plain text body.
func Read(body string) Email { return NewParser().Parse(body) }

// ParseReply returns only the visible reply, as EmailReplyParser::parseReply does.
func ParseReply(body string) string { return Read(body).VisibleText() }

func (p *Parser) header(s string) bool {
	for _, r := range p.rules {
		if _, ok := r.match(s); ok {
			return true
		}
	}
	return false
}

// Parse reads bottom-up, closing a signature only when a preceding line exists.
func (p *Parser) Parse(body string) Email {
	if p.signature == nil || p.rules == nil {
		q := *p
		if q.signature == nil {
			q.signature = defaults().signature
		}
		if q.rules == nil {
			q.rules = defaults().rules
		}
		return q.Parse(body)
	}
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	for _, r := range p.rules {
		if capture, ok := r.match(body); ok && strings.Contains(capture, "\n") {
			body = fold(body, capture)
		}
	}
	lines := strings.Split(body, "\n")
	var parts []FragmentDTO
	end := len(lines)
	quoted, empty := false, true
	finish := func(start int, sig bool) {
		parts = append(parts, FragmentDTO{lines[start:end:end], quoted || sig || empty, sig, quoted})
		end = start
		empty = true
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if !p.signature.MatchString(line) {
			line = strings.TrimRight(line, trim)
			lines[i] = line
		}
		blank := line == "" || line == "0"
		q := strings.HasPrefix(line, ">")
		if i+1 < end {
			first := lines[i+1]
			switch {
			case p.signature.MatchString(first):
				finish(i+1, true)
			case blank && p.header(first):
				quoted = true
				finish(i+1, false)
			case q != quoted && !(quoted && (blank || p.header(line))):
				finish(i+1, false)
			}
		}
		if end == i+1 {
			quoted = q
		}
		empty = empty && line == ""
	}
	finish(0, false)
	slices.Reverse(parts)
	if p.Builder != nil {
		return p.Builder(parts)
	}
	e := Email{make([]Fragment, len(parts))}
	for i, d := range parts {
		e.Fragments[i] = d.Build()
	}
	return e
}

// fold uses a prefix table for non-overlapping literal replacement, even on repeated bytes.
func fold(body, s string) string {
	table := make([]int, len(s))
	advance := func(j int, c byte) int {
		for j > 0 && s[j] != c {
			j = table[j-1]
		}
		if s[j] == c {
			j++
		}
		return j
	}
	for i := 1; i < len(s); i++ {
		table[i] = advance(table[i-1], s[i])
	}
	out := []byte(body)
	replacement := strings.ReplaceAll(s, "\n", " ")
	for i, j := 0, 0; i < len(body); i++ {
		j = advance(j, body[i])
		if j == len(s) {
			copy(out[i+1-j:], replacement)
			j = 0
		}
	}
	return string(out)
}

// Go matches runes. Project each byte to one rune for the non-UTF PCRE expressions.
func (r rule) match(s string) (string, bool) {
	if r.scanner != 0 {
		return scan(s, r.scanner-1)
	}
	if r.unicode && !utf8.ValidString(s) {
		return "", false
	}
	subject := s
	if r.bytes && strings.IndexFunc(s, func(c rune) bool { return c >= 128 }) >= 0 {
		var b strings.Builder
		for i := 0; i < len(s); i++ {
			b.WriteRune(rune(s[i]))
		}
		subject = b.String()
	}
	m := r.re.FindStringSubmatchIndex(subject)
	if len(m) < 4 || m[2] < 0 {
		return "", m != nil
	}
	if len(subject) != len(s) {
		return s[utf8.RuneCountInString(subject[:m[2]]):utf8.RuneCountInString(subject[:m[3]])], true
	}
	return s[m[2]:m[3]], true
}
