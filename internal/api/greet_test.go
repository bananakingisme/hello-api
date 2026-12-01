package api

import (
	"errors"
	"strings"
	"testing"
)

func TestGreet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string // test case name
		inName  string
		inLang  string
		want    string
		wantErr error
	}{
		{name: "plain english", inName: "Viktor", inLang: "en", want: "Hello, Viktor!"},
		{name: "empty lang defaults to english", inName: "Ann", inLang: "", want: "Hello, Ann!"},
		{name: "czech", inName: "Viktor", inLang: "cs", want: "Ahoj, Viktor!"},
		{name: "german", inName: "Jana", inLang: "de", want: "Hallo, Jana!"},
		{name: "lang is case-insensitive", inName: "Jana", inLang: "DE", want: "Hallo, Jana!"},
		{name: "empty name becomes World", inName: "", inLang: "en", want: "Hello, World!"},
		{name: "whitespace name becomes World", inName: "   ", inLang: "en", want: "Hello, World!"},
		{name: "name is trimmed", inName: "  Bob  ", inLang: "en", want: "Hello, Bob!"},
		{name: "unicode name", inName: "Žofie", inLang: "cs", want: "Ahoj, Žofie!"},
		{name: "exactly max length is fine", inName: strings.Repeat("a", MaxNameLen), inLang: "en",
			want: "Hello, " + strings.Repeat("a", MaxNameLen) + "!"},
		// 50 two-byte characters = 100 bytes but only 50 characters: must be accepted.
		{name: "max length counts characters not bytes", inName: strings.Repeat("ž", MaxNameLen), inLang: "cs",
			want: "Ahoj, " + strings.Repeat("ž", MaxNameLen) + "!"},
		{name: "too long", inName: strings.Repeat("a", MaxNameLen+1), inLang: "en", wantErr: ErrNameTooLong},
		{name: "unknown lang", inName: "Bob", inLang: "xx", wantErr: ErrUnsupportedLang},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Greet(tc.inName, tc.inLang)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Greet(%q, %q) error = %v, want %v", tc.inName, tc.inLang, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Greet(%q, %q) unexpected error: %v", tc.inName, tc.inLang, err)
			}
			if got != tc.want {
				t.Errorf("Greet(%q, %q) = %q, want %q", tc.inName, tc.inLang, got, tc.want)
			}
		})
	}
}
