// Package laravelreply configures the parser from Laravel's environment.
package laravelreply

import (
	reply "github.com/bowerbird-si/laravel-go-email-reply-parser"
	"go.laravel.com/config"
)

// New reads REPLY_SIGNATURE and appends REPLY_HEADER after the standard headers.
func New(env *config.Env) (*reply.Parser, error) {
	p := reply.NewParser()
	if s, ok := env.Lookup("REPLY_SIGNATURE"); ok {
		if err := p.SetSignatureRegex(s); err != nil {
			return nil, err
		}
	}
	if s, ok := env.Lookup("REPLY_HEADER"); ok {
		if err := p.SetQuoteHeadersRegex(append(p.QuoteHeadersRegex(), s)); err != nil {
			return nil, err
		}
	}
	return p, nil
}
