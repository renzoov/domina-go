package main

import (
	"errors"
	"fmt"
	"testing"
)

var ErrVacio = errors.New("texto vacío")

func Leer(s string) error {
	if s == "" {
		return fmt.Errorf("leer: %w", ErrVacio)
	}
	return nil
}

func TestLeer(t *testing.T) {
	if err := Leer(""); !errors.Is(err, ErrVacio) {
		t.Errorf("Leer(\"\") = %v, quería ErrVacio", err)
	}
	if err := Leer("hola"); err != nil {
		t.Errorf("Leer(%q) = %v, no quería error", "hola", err)
	}
}
