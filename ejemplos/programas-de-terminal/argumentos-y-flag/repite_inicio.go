package main

import (
	"flag"
	"io"
	"os"
)

func ejecutar(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("saludar", flag.ContinueOnError)
	veces := fs.Int("veces", 1, "cuántas veces")
	// Añade la opción booleana «grito»
	if err := fs.Parse(args); err != nil {
		return err
	}
	for _, nombre := range fs.Args() {
		_ = nombre
		_ = veces
	}
	return nil
}

func main() {
	ejecutar([]string{"-veces", "2", "Ana"}, os.Stdout)
	ejecutar([]string{"-grito", "Beto"}, os.Stdout)
}
