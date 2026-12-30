# laravel-go-email-reply-parser

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-email-reply-parser/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-email-reply-parser/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-email-reply-parser) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-email-reply-parser/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2047%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`willdurand/email-reply-parser`](https://github.com/willdurand/EmailReplyParser): extract the visible reply from a plain text email.

Use this after decoding the plain text part of an inbound message. Keep the reply for a ticket comment or inspect every fragment before deciding what to store.

**Status:** alpha. The API may change in a minor release.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-email-reply-parser@v0.1.0
```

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

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [willdurand/email-reply-parser](https://github.com/willdurand/EmailReplyParser) 2.10.0 (commit `f25f8c6c3cb8`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 33 | 30 | 3 | 0 | 47 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-email-reply-parser/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

The default expressions keep their PHP spelling. Custom headers and signatures use Go regex syntax without PHP delimiters. Invalid expressions return an error. Use a first capture for wrapped headers. Custom expressions use Go rune matching. Native matching does not reproduce PHP runtime PCRE resource limits.

The API takes a string, which may hold any bytes. For a missing body, construct an empty email. An empty string produces one hidden fragment.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-email-reply-parser/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-email-reply-parser` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
7 tests · 47 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-email-reply-parser`](https://github.com/bowerbird-si/laravel-rust-email-reply-parser): the Rust version of this package.
- [`laravel-go-mail-mime`](https://github.com/bowerbird-si/laravel-go-mail-mime): decode the plain text part before extracting a reply.
- [`laravel-go-imap`](https://github.com/bowerbird-si/laravel-go-imap): fetch inbound messages from a mailbox.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [willdurand/email-reply-parser](https://github.com/willdurand/EmailReplyParser). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
