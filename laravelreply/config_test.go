package laravelreply

import (
	"go.laravel.com/config"
	"testing"
)

func TestInbound(t *testing.T) {
	p, err := New(config.NewEnv(map[string]string{"REPLY_SIGNATURE": "^END$", "REPLY_HEADER": "^(Desk:)$"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"OK\nEND\nTeam", "OK\n\nDesk:\n> old", "OK\n\nOn Monday wrote:\n> old"} {
		if p.Parse(body).VisibleText() != "OK" {
			t.Fatal(body)
		}
	}
	for _, key := range []string{"REPLY_HEADER", "REPLY_SIGNATURE"} {
		if _, err := New(config.NewEnv(map[string]string{key: "("})); err == nil {
			t.Fatal(key)
		}
	}
}
