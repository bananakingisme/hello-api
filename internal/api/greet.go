package api

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxNameLen is the longest name (in characters, not bytes) Greet accepts.
const MaxNameLen = 50

// Sentinel errors. Handlers map them to 400 responses with errors.Is.
var (
	ErrNameTooLong     = errors.New("name too long")
	ErrUnsupportedLang = errors.New("unsupported language")
)

// greetings maps a language code to a format string with one %s for the name.
var greetings = map[string]string{
	"en": "Hello, %s!",
	"cs": "Ahoj, %s!",
	"de": "Hallo, %s!",
}

// Greet builds a greeting for name in lang.
//
// Rules:
//   - name is trimmed; an empty name becomes "World".
//   - a name longer than MaxNameLen characters returns ErrNameTooLong.
//   - lang "" means "en"; lang is case-insensitive.
//   - an unknown lang returns ErrUnsupportedLang.
func Greet(name, lang string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "World"
	}
	if utf8.RuneCountInString(name) > MaxNameLen {
		return "", fmt.Errorf("%w: max %d characters", ErrNameTooLong, MaxNameLen)
	}

	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		lang = "en"
	}
	format, ok := greetings[lang]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedLang, lang)
	}
	return fmt.Sprintf(format, name), nil
}
