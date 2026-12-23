package main

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// EnArchivo busca dentro de un archivo. Los binarios se saltan sin dar error.
func EnArchivo(ruta, texto string, sinCaso bool) ([]Hallazgo, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Un texto no lleva bytes a cero; un binario, casi siempre, y pronto
	inicio := make([]byte, 512)
	n, err := io.ReadFull(f, inicio)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, err
	}
	inicio = inicio[:n]
	if bytes.IndexByte(inicio, 0) >= 0 {
		return nil, nil
	}
	return Buscar(io.MultiReader(bytes.NewReader(inicio), f), texto, sinCaso)
}

// Archivos da las rutas de todos los archivos de una carpeta. No entra en las ocultas, como .git.
func Archivos(raiz string) ([]string, error) {
	var rutas []string
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ruta != raiz && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			rutas = append(rutas, ruta)
		}
		return nil
	})
	return rutas, err
}
