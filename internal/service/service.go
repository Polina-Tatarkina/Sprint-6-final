package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return "", errors.New("Входная строка пуста")
	}

	if isMorse(input) {
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil
}

func isMorse(s string) bool {
	allowed := map[rune]bool{
		'.': true,
		'-': true,
	}

	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		if !allowed[r] {
			return false
		}
	}

	return strings.ContainsAny(s, ".-")
}
