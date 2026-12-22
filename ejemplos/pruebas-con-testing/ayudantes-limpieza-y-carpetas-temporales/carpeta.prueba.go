package main

import (
	"os"
	"path/filepath"
	"testing"
)

func Contar(carpeta string) (int, error) {
	e, err := os.ReadDir(carpeta)
	return len(e), err
}

func TestContar(t *testing.T) {
	dir := t.TempDir() // vacía, y solo para esta prueba
	os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), nil, 0o644)

	got, err := Contar(dir)
	if err != nil || got != 2 {
		t.Errorf("Contar = %d, %v; quería 2", got, err)
	}
}
