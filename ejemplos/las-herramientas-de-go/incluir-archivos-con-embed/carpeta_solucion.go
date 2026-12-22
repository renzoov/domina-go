package main

import (
	"fmt"
	"io/fs"
	"testing/fstest"
)

func leerTodo(carpeta fs.FS) []string {
	nombres, err := fs.Glob(carpeta, "*.txt")
	if err != nil {
		return nil
	}
	return nombres
}

func main() {
	prueba := fstest.MapFS{
		"hola.txt":  {Data: []byte("Hola")},
		"foto.png":  {Data: []byte("…")},
		"adios.txt": {Data: []byte("Adiós")},
	}
	fmt.Println(leerTodo(prueba))
}
