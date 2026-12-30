package emailreplyparser

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestPHP(t *testing.T) {
	path := os.Getenv("REPLY_CASES")
	if path == "" {
		path = "testdata/conformance/mail.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Cases []struct {
			ID, Body, Header, Signature string
			Builder                     bool
			Out                         struct {
				Visible string
				Parts   [][]any
			}
		}
	}
	if err = json.Unmarshal(data, &corpus); err != nil || len(corpus.Cases) == 0 {
		t.Fatal(err)
	}
	for _, c := range corpus.Cases {
		p := NewParser()
		if c.Header != "" {
			if err = p.SetQuoteHeadersRegex([]string{c.Header}); err != nil {
				t.Fatal(err)
			}
		}
		if c.Signature != "" {
			if err = p.SetSignatureRegex(c.Signature); err != nil {
				t.Fatal(err)
			}
		}
		if c.Builder {
			p.Builder = func(ds []FragmentDTO) Email {
				var e Email
				for _, d := range ds {
					d.Lines = append(d.Lines, "!")
					e.Fragments = append(e.Fragments, d.Build())
				}
				return e
			}
		}
		b, err := hex.DecodeString(c.Body)
		if err != nil {
			t.Fatal(err)
		}
		e := p.Parse(string(b))
		var parts [][]any
		for _, f := range e.Fragments {
			parts = append(parts, []any{hex.EncodeToString([]byte(f.String())), f.Hidden, f.Signature, f.Quoted, f.IsEmpty()})
		}
		if !reflect.DeepEqual(parts, c.Out.Parts) || hex.EncodeToString([]byte(e.VisibleText())) != c.Out.Visible {
			t.Errorf("%s %q got %v want %v", c.ID, b, parts, c.Out.Parts)
		}
	}
}
func TestPatterns(t *testing.T) {
	p := NewParser()
	h, s := p.QuoteHeadersRegex(), p.SignatureRegex()
	if len(h) != 21 || p.SetQuoteHeadersRegex(h) != nil || p.SetSignatureRegex(s) != nil {
		t.Fatal(h)
	}
	if p.SetSignatureRegex("(") == nil || p.SetQuoteHeadersRegex([]string{"("}) == nil {
		t.Fatal("invalid")
	}
	if p.Parse("OK\n\nOn Tue wrote:\n> old").VisibleText() != "OK" || p.Parse("OK\n--\nsig").VisibleText() != "OK" {
		t.Fatal("reuse")
	}
	if err := p.SetQuoteHeadersRegex(nil); err != nil || p.Parse("On Tue wrote:\n> old").VisibleText() != "On Tue wrote:" {
		t.Fatal(err)
	}
}
func TestSizes(t *testing.T) {
	for _, n := range []int{2000, 4000, 8000} {
		body := strings.Repeat("x", 100*n)
		if ParseReply(body+"\n"+strings.Repeat("> old\n", n)) != body {
			t.Fatal(n)
		}
	}
}
func FuzzRead(f *testing.F) {
	f.Add("yes\n> x")
	f.Fuzz(func(t *testing.T, s string) {
		for _, p := range Read(s).Fragments {
			if (p.Quoted || p.Signature || p.IsEmpty()) && !p.Hidden {
				t.Fatal(p)
			}
		}
	})
}
func FuzzFold(f *testing.F) {
	f.Add("ab\nab\n", "ab\n")
	f.Fuzz(func(t *testing.T, s, x string) {
		if x != "" && fold(s, x) != strings.ReplaceAll(s, x, strings.ReplaceAll(x, "\n", " ")) {
			t.Fatal("fold")
		}
	})
}
func TestCustomBytes(t *testing.T) {
	var p Parser
	if p.SignatureRegex() == "" || len(p.QuoteHeadersRegex()) != 21 {
		t.Fatal("defaults")
	}
	if err := p.SetQuoteHeadersRegex([]string{"(?ms)^(Reply.+?:)$"}); err != nil {
		t.Fatal(err)
	}
	if p.Parse("Reply\n\xff:").VisibleText() != "Reply \xff:" {
		t.Fatal("bytes")
	}
}

func TestMissingBody(t *testing.T) {
	var missing Email
	if len(missing.Fragments) != 0 || missing.VisibleText() != "" {
		t.Fatal(missing)
	}
	empty := Read("")
	if len(empty.Fragments) != 1 || !empty.Fragments[0].IsEmpty() || !empty.Fragments[0].Hidden {
		t.Fatal(empty)
	}
	if (Fragment{Content: " "}).IsEmpty() {
		t.Fatal("space is content")
	}
}
