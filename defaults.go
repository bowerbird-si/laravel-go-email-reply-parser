// Port of willdurand/email-reply-parser 2.10.0 (MIT). See NOTICE.

package emailreplyparser

const signatureSource = `/(?:^\s*--|^\s*__|^-\w|^-- $)|(?:^Sent from (my|Mail) (?:\s*\w+){1,4}$)|(?:^={30,}$)$/s`
const signatureNative = `(?s)(?:^[\t-\r ]*--|^[\t-\r ]*__|^-\w|^-- $)|(?:^Sent from (my|Mail) (?:[\t-\r ]*\w+){1,4}$)|(?:^={30,}$)$`

// PHP spelling, native equivalent, and UTF mode. The first five use a bounded scanner.
var headers = []struct {
	source, pattern string
	unicode         bool
}{
	{`/^.{0,5}(On(?:(?!\bOn\b|\bwrote(\s|\xc2\xa0)?:).){0,1000}wrote(\s|\xc2\xa0)?:)$/ms`, ``, false},
	{`/^.{0,5}(Le\b(?:(?!\bLe\b|\bécrit(\s|\xc2\xa0)?:).){0,1000}écrit(\s|\xc2\xa0)?:)$/ms`, ``, false},
	{`/^.{0,5}(El(?:(?!\bEl\b|\bescribió\s?:).){0,1000}escribió\s?:)$/ms`, ``, false},
	{`/^.{0,5}(El(?:(?!\bEl\b|\bha escrit\s?:).){0,1000}ha escrit\s?:)$/ms`, ``, false},
	{`/^.{0,5}(Il(?:(?!\bIl\b|\bscritto(\s|\xc2\xa0)?:).){0,1000}scritto(\s|\xc2\xa0)?:)$/ms`, ``, false},
	{`/^[\S\s]+ (написа(л|ла|в)+)+:$/msu`, `(?ms)^.+ (написа(?:л|ла|в)+)+:$`, true},
	{`/^\s*(Op\s.+?(schreef|geschreven).+:)$/ms`, `(?ms)^[\t-\r ]*(Op[\t-\r ].+?(?:schreef|geschreven).+:)$`, false},
	{`/^\s*((W\sdniu|Dnia)\s.+?(pisze|napisał(\(a\))?):)$/msu`, `(?ms)^[\t-\r\x{85}\pZ ]*((?:W[\t-\r\x{85}\pZ ]dniu|Dnia)[\t-\r\x{85}\pZ ].+?(?:pisze|napisał(?:\(a\))?):)$`, true},
	{`/^\s*(Den\s.+\sskrev\s.+:)$/m`, `(?m)^[\t-\r ]*(Den[\t-\r ].+[\t-\r ]skrev[\t-\r ].+:)$`, false},
	{`/^\s*(Am\s.+\sum\s.+\sschrieb\s.+:)$/m`, `(?m)^[\t-\r ]*(Am[\t-\r ].+[\t-\r ]um[\t-\r ].+[\t-\r ]schrieb[\t-\r ].+:)$`, false},
	{`/^(在.+写道：)$/ms`, `(?ms)^(\xe5\x9c\xa8.+\xe5\x86\x99\xe9\x81\x93\xef\xbc\x9a)$`, false},
	{`/^(20[0-9]{2}\..+\s작성:)$/m`, `(?m)^(20[0-9]{2}\..+[\t-\r ]\xec\x9e\x91\xec\x84\xb1:)$`, false},
	{`/^(20[0-9]{2}\/.+のメッセージ:)$/m`, `(?m)^(20[0-9]{2}\/.+\xe3\x81\xae\xe3\x83\xa1\xe3\x83\x83\xe3\x82\xbb\xe3\x83\xbc\xe3\x82\xb8:)$`, false},
	{`/^(.+\s<.+>\sschrieb:)$/m`, `(?m)^(.+[\t-\r ]<.+>[\t-\r ]schrieb:)$`, false},
	{`/^\s*(From\s?:.+\s?(\[|<).+(\]|>))/mu`, `(?m)^[\t-\r\x{85}\pZ ]*(From[\t-\r\x{85}\pZ ]?:.+[\t-\r\x{85}\pZ ]?(\[|<).+(\]|>))`, true},
	{`/^\s*(发件人\s?:.+\s?(\[|<).+(\]|>))/mu`, `(?m)^[\t-\r\x{85}\pZ ]*(发件人[\t-\r\x{85}\pZ ]?:.+[\t-\r\x{85}\pZ ]?(\[|<).+(\]|>))`, true},
	{`/^\s*(De\s?:.+\s?(\[|<).+(\]|>))/mu`, `(?m)^[\t-\r\x{85}\pZ ]*(De[\t-\r\x{85}\pZ ]?:.+[\t-\r\x{85}\pZ ]?(\[|<).+(\]|>))`, true},
	{`/^\s*(Van\s?:.+\s?(\[|<).+(\]|>))/mu`, `(?m)^[\t-\r\x{85}\pZ ]*(Van[\t-\r\x{85}\pZ ]?:.+[\t-\r\x{85}\pZ ]?(\[|<).+(\]|>))`, true},
	{`/^\s*(Da\s?:.+\s?(\[|<).+(\]|>))/mu`, `(?m)^[\t-\r\x{85}\pZ ]*(Da[\t-\r\x{85}\pZ ]?:.+[\t-\r\x{85}\pZ ]?(\[|<).+(\]|>))`, true},
	{`/^(20[0-9]{2}\-(?:0?[1-9]|1[012])\-(?:0?[0-9]|[1-2][0-9]|3[01]|[1-9])\s[0-2]?[0-9]:\d{2}\s.+?:)$/ms`, `(?ms)^(20[0-9]{2}\-(?:0?[1-9]|1[012])\-(?:0?[0-9]|[1-2][0-9]|3[01]|[1-9])[\t-\r ][0-2]?[0-9]:\d{2}[\t-\r ].+?:)$`, false},
	{`/^\s*([a-z]{3,4}\.\s.+\sskrev\s.+:)$/ms`, `(?ms)^[\t-\r ]*([a-z]{3,4}\.[\t-\r ].+[\t-\r ]skrev[\t-\r ].+:)$`, false},
}
