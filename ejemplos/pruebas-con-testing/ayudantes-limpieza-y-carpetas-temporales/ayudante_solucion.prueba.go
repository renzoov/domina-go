package main

import (
	"os"
	"path/filepath"
	"testing"
)

func crear(t *testing.T, texto string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "datos.txt")
	if err := os.WriteFile(ruta, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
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
