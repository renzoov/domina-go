package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	os.MkdirAll("musica/rock", 0o755)
	os.WriteFile("musica/lista.txt", nil, 0o644)
	os.WriteFile("musica/rock/tema.mp3", nil, 0o644)

	err := filepath.WalkDir("musica", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // sin permiso, por ejemplo
		}
		fmt.Println(filepath.ToSlash(ruta))
		return nil
	})
	fmt.Println(err)
}
