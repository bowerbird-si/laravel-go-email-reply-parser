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
