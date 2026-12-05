package seo

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

var (
	tag        = regexp.MustCompile(`<[^>]+>`)
	entity     = regexp.MustCompile(`&(#[xX]?[0-9a-fA-F]+|[a-zA-Z]+);`)
	whitespace = regexp.MustCompile(`\s+`)
)

var namedEntities = map[string]string{
	"amp": "&", "lt": "<", "gt": ">", "quot": `"`, "apos": "'", "nbsp": " ",
	"ndash": "–", "mdash": "—", "hellip": "…", "lsquo": "‘", "rsquo": "’",
	"ldquo": "“", "rdquo": "”", "laquo": "«", "raquo": "»", "copy": "©",
	"reg": "®", "trade": "™",
}

// PlainText turns an HTML snippet (like a meetup description) into a meta
// description: tags stripped, entities decoded, whitespace collapsed, cut at a
// word boundary near maxLen. Lengths count UTF-16 units, as in the Adonis app.
func PlainText(html string, maxLen int) string {
	if html == "" {
		return ""
	}
	text := tag.ReplaceAllString(html, " ")
	text = entity.ReplaceAllStringFunc(text, decodeEntity)
	text = strings.TrimSpace(whitespace.ReplaceAllString(text, " "))

	units := utf16.Encode([]rune(text))
	if len(units) <= maxLen {
		return text
	}
	cut := units[:maxLen]
	head := cut
	if space := lastSpace(cut); space > maxLen-30 {
		head = cut[:space]
	}
	return strings.TrimRight(string(utf16.Decode(head)), " \t\n\r") + "…"
}

func lastSpace(units []uint16) int {
	for i := len(units) - 1; i >= 0; i-- {
		if units[i] == ' ' {
			return i
		}
	}
	return -1
}

func decodeEntity(match string) string {
	ref := match[1 : len(match)-1]
	if ref[0] != '#' {
		if decoded, ok := namedEntities[strings.ToLower(ref)]; ok {
			return decoded
		}
		return match
	}
	base, digits := 10, ref[1:]
	if digits != "" && (digits[0] == 'x' || digits[0] == 'X') {
		base, digits = 16, digits[1:]
	}
	code, err := strconv.ParseInt(digits, base, 32)
	if err != nil || code > 0x10FFFF {
		return match
	}
	return string(rune(code))
}
