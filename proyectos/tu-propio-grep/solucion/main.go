package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
)

func main() {
	os.Exit(Ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// Ejecutar es el programa entero: grep [-i] [-j 8] texto [carpeta].
// Da 0 si encontró algo, 1 si no encontró nada y 2 si algo falló.
func Ejecutar(args []string, salida, errores io.Writer) int {
	opciones := flag.NewFlagSet("grep", flag.ContinueOnError)
	opciones.SetOutput(errores)
	sinCaso := opciones.Bool("i", false, "no distinguir mayúsculas")
	trabajadores := opciones.Int("j", runtime.NumCPU(), "archivos a la vez")
	if err := opciones.Parse(args); err != nil {
		return 2
	}
	if opciones.NArg() < 1 || opciones.NArg() > 2 || *trabajadores < 1 {
		fmt.Fprintln(errores, "uso: grep [-i] [-j 8] texto [carpeta]")
		return 2
	}
	texto, raiz := opciones.Arg(0), "."
	if opciones.NArg() == 2 {
		raiz = opciones.Arg(1)
	}
	rutas, err := Archivos(raiz)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 2
	}

	codigo := 1
	for _, r := range Repartir(rutas, *trabajadores, func(ruta string) ([]Hallazgo, error) { return EnArchivo(ruta, texto, *sinCaso) }) {
		if r.Err != nil {
			fmt.Fprintln(errores, r.Err)
			codigo = 2
		}
		for _, h := range r.Hallazgos {
			fmt.Fprintf(salida, "%s:%d: %s\n", r.Ruta, h.Linea, h.Texto)
			if codigo == 1 {
				codigo = 0
			}
		}
	}
	return codigo
}
