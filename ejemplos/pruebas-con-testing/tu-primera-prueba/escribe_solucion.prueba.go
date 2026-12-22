package main

import (
	"strings"
	"testing"
)

func Iniciales(nombre string) string {
	r := ""
	for _, p := range strings.Fields(nombre) {
		r += strings.ToUpper(p[:1])
	}
	return r
}

func TestIniciales(t *testing.T) {
	got := Iniciales("ana ruiz")
	if got != "AR" {
		t.Errorf("Iniciales(%q) = %q, quería %q", "ana ruiz", got, "AR")
	}
}
