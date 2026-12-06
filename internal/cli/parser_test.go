package cli

import (
	"slices"
	"testing"
)

func TestTokenize(t *testing.T) {
	for _, tc := range []struct {
		name string
		line string
		want []string
		bad  bool
	}{
		{name: "blank", line: " \t "},
		{name: "quoted", line: ` SET "key space" "  value  " `, want: []string{"SET", "key space", "  value  "}},
		{name: "empty", line: `SET key ""`, want: []string{"SET", "key", ""}},
		{name: "literal backslash", line: `SET key "C:\tmp"`, want: []string{"SET", "key", `C:\tmp`}},
		{name: "unicode whitespace", line: "GET\u2003東京", want: []string{"GET", "東京"}},
		{name: "unclosed quote", line: `GET "key`, bad: true},
		{name: "missing separator", line: `GET "key"x`, bad: true},
		{name: "quote in bare token", line: `GET k"ey"`, bad: true},
		{name: "embedded carriage return", line: "SET key \"a\rb\"", bad: true},
		{name: "embedded newline", line: "SET key \"a\nb\"", bad: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tokenize(tc.line)
			if (err != nil) != tc.bad || !slices.Equal(got, tc.want) {
				t.Fatalf("tokenize(%q) = (%q, %v), want tokens %q and error %t", tc.line, got, err, tc.want, tc.bad)
			}
		})
	}
}
