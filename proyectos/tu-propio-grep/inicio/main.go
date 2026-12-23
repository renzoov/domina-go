package main

import (
	"io"
	"os"
)

func main() {
	os.Exit(Ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// Ejecutar es el programa entero: grep [-i] [-j 8] texto [carpeta].
// Da 0 si encontró algo, 1 si no encontró nada y 2 si algo falló.
func Ejecutar(args []string, salida, errores io.Writer) int {
	// Paso 5: escribe aquí
	return 0
}
