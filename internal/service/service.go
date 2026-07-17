package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func checkMorse(s string) bool {
	for _, ch := range s {
		switch ch {
		case '.', '-', ' ':
			continue
		default:
			return false
		}
	}
	return true
}

func Convertation(s string) (string, error) {
	clearS := strings.TrimSpace(s)
	if clearS == "" {
		return "", nil
	}

	if checkMorse(clearS) {
		return morse.ToText(clearS), nil
	}
	return morse.ToMorse(clearS), nil
}
