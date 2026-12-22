package main

import (
	"strings"
	"testing"
)

func Iniciales(nombre string) string {
	r := ""
	for _, p := range strings.Fields(nombre) {
		r += p[:1]
	}
	return r
}

func TestIniciales(t *testing.T) {
}
