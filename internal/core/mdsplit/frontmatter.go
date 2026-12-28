package mdsplit

import "bytes"

// WithoutFrontMatter skips a leading YAML mapping delimited by lines of three
// dashes. Require a key so a thematic break followed by a Setext heading is
// still rendered as Markdown. An unterminated block is left intact.
func WithoutFrontMatter(doc []byte) []byte {
	line, rest, ok := bytes.Cut(doc, []byte("\n"))
	if !ok || string(bytes.TrimSuffix(line, []byte("\r"))) != "---" {
		return doc
	}

	hasKey := false
	for len(rest) > 0 {
		line, rest, _ = bytes.Cut(rest, []byte("\n"))
		line = bytes.TrimSuffix(line, []byte("\r"))
		if string(line) == "---" {
			if hasKey {
				return rest
			}
			return doc
		}
		if hasKey || len(bytes.TrimSpace(line)) == 0 || bytes.HasPrefix(bytes.TrimSpace(line), []byte("#")) {
			continue
		}
		key, value, found := bytes.Cut(line, []byte(":"))
		if !found || len(bytes.TrimSpace(key)) == 0 || (len(value) != 0 && value[0] != ' ' && value[0] != '\t') {
			return doc
		}
		hasKey = true
	}
	return doc
}
