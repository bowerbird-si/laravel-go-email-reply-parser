# Migrating from PHP

| PHP 2.10.0 | Go |
| --- | --- |
| `EmailReplyParser::read` | `Read` |
| `EmailReplyParser::parseReply` | `ParseReply` |
| `EmailParser::parse` | `NewParser().Parse` |
| `getQuoteHeadersRegex / setQuoteHeadersRegex` | `QuoteHeadersRegex / SetQuoteHeadersRegex` |
| `getSignatureRegex / setSignatureRegex` | `SignatureRegex / SetSignatureRegex` |
| `createEmail / FragmentDTO` | `Parser.Builder / FragmentDTO.Build` |
| `Email::getFragments / getVisibleText` | `Fragments / VisibleText` |
| `getContent / __toString` | `Content / String` |
| `isHidden / isSignature / isQuoted / isEmpty` | `Hidden / Signature / Quoted / IsEmpty` |

The parser normalizes CRLF and CR to LF. For each of 21 patterns in order it folds every literal copy of the first matching capture onto one line. It reads upward, keeping hidden parts in reading order. A line starting with `>` is quoted. A signature closes when the parser reaches a preceding line. A marker on the first line can remain visible.

The defaults recognize English, French, Spanish, Catalan, Italian, Russian, Ukrainian, Dutch, Polish, Scandinavian, German, Chinese, Korean and Japanese headers and numeric dates. Mobile footers, dashes, underscores and rows of at least 30 equals signs can start signatures. Whitespace alone and the string `0` can act as separators. A fragment is empty only when removing LF leaves zero bytes.

The default expressions keep their PHP spelling. Custom headers and signatures use Go regex syntax without PHP delimiters. Invalid expressions return an error. Use a first capture for wrapped headers. Custom expressions use Go rune matching. Native matching does not reproduce PHP runtime PCRE resource limits.

The API takes a string, which may hold any bytes. For a missing body, construct an empty email. An empty string produces one hidden fragment.
