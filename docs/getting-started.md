# Extract an inbound reply

Install the package for Laravel for Go 0.7.

```sh
go get github.com/bowerbird-si/laravel-go-email-reply-parser@v0.1.0
```

Fetch a message with [laravel-go-imap](https://github.com/bowerbird-si/laravel-go-imap), then use [laravel-go-mail-mime](https://github.com/bowerbird-si/laravel-go-mail-mime) to decode its plain text part. Both steps are optional if the inbound handler already supplies text. Neither package is a dependency.

Pass that text as `body` in the following example. The ticket comment should contain only “Tuesday works.”

```go
package emailreplyparser_test

import (
	"fmt"
	reply "github.com/bowerbird-si/laravel-go-email-reply-parser"
)

func Example() {
	body := "Tuesday works.\n\nOn Monday, Desk wrote:\n> When?"
	fmt.Println(reply.ParseReply(body))
	// Output: Tuesday works.
}
```

## Application settings

Call `laravelreply.New(env)` with a Laravel `*config.Env`. The core package has no framework imports. Set `REPLY_HEADER` to `^(Desk:)$` to recognize an additional header. Set `REPLY_SIGNATURE` to `^END$` to replace the standard signature markers. Check the returned error at startup and reuse the configured parser across messages.

Call `p.Parse(body).VisibleText()` in the handler. For a body containing “OK”, “END” and “Team” on separate lines, the result is “OK”.

See [the PHP mapping](migrating-from-php.md) and [input handling](security.md).
