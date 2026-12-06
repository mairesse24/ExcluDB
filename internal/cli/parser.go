package cli

import (
	"errors"
	"strings"
	"unicode"
)

var errSyntax = errors.New("malformed command")

// tokenize accepts unquoted tokens and whole double-quoted tokens. Quotes
// delimit literal bytes and have no escape sequences.
func tokenize(line string) ([]string, error) {
	if strings.ContainsAny(line, "\r\n") {
		return nil, errSyntax
	}

	var tokens []string
	for {
		line = strings.TrimLeftFunc(line, unicode.IsSpace)
		if line == "" {
			return tokens, nil
		}
		if line[0] == '"' {
			end := strings.IndexByte(line[1:], '"')
			if end < 0 {
				return nil, errSyntax
			}
			tokens = append(tokens, line[1:end+1])
			line = line[end+2:]
			if strings.TrimLeftFunc(line, unicode.IsSpace) == line && line != "" {
				return nil, errSyntax
			}
			continue
		}

		end := strings.IndexFunc(line, unicode.IsSpace)
		if end < 0 {
			end = len(line)
		}
		token := line[:end]
		if strings.ContainsRune(token, '"') {
			return nil, errSyntax
		}
		tokens = append(tokens, token)
		line = line[end:]
	}
}
