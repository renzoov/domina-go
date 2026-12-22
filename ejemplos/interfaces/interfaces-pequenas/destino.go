package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func saludar(w io.Writer, nombre string) {
	fmt.Fprintf(w, "Hola, %s\n", nombre)
}

func main() {
	saludar(os.Stdout, "Ana")

	var b strings.Builder
	saludar(&b, "Beto")
	fmt.Println(len(b.String()), "bytes guardados")
}
