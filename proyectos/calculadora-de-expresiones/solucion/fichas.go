package main

import (
	"errors"
	"strings"
)

// Partir corta una cuenta en fichas: números, signos y paréntesis.
func Partir(texto string) ([]string, error) {
	var fichas []string
	numero := ""
	for _, r := range texto + " " { // el espacio final cierra el último número
		if r >= '0' && r <= '9' || r == '.' {
			numero += string(r)
			continue
		}
		if numero != "" {
			fichas = append(fichas, numero)
			numero = ""
		}
		switch {
		case r == ' ':
		case strings.ContainsRune("+-*/()", r):
			fichas = append(fichas, string(r))
		default:
			return nil, errors.New("no entiendo «" + string(r) + "»")
		}
	}
	return fichas, nil
}
