package main

import (
	"fmt"
	"io/fs"
	"testing/fstest"
)

func leerTodo(carpeta fs.FS) []string {
	// fs.Glob(carpeta, patrón) devuelve los nombres y un error
	return nil
}

func main() {
	prueba := fstest.MapFS{
		"hola.txt":  {Data: []byte("Hola")},
		"foto.png":  {Data: []byte("…")},
		"adios.txt": {Data: []byte("Adiós")},
	}
	fmt.Println(leerTodo(prueba))
}
