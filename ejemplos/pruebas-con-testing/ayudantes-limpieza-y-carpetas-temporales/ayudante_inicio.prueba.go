package main

import (
	"os"
	"testing"
)

func crear(t *testing.T, texto string) string {
	return ""
}

func TestLeer(t *testing.T) {
	ruta := crear(t, "hola")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hola" {
		t.Errorf("leí %q", b)
	}
}
