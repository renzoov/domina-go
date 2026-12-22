package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func ejecutar(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("saludar", flag.ContinueOnError)
	veces := fs.Int("veces", 1, "cuántas veces")
	grito := fs.Bool("grito", false, "en mayúsculas")
	if err := fs.Parse(args); err != nil {
		return err
	}
	for _, nombre := range fs.Args() {
		texto := "Hola, " + nombre
		if *grito {
			texto = strings.ToUpper(texto)
		}
		for range *veces {
			fmt.Fprintln(w, texto)
		}
	}
	return nil
}

func main() {
	ejecutar([]string{"-veces", "2", "Ana"}, os.Stdout)
	ejecutar([]string{"-grito", "Beto"}, os.Stdout)
}
