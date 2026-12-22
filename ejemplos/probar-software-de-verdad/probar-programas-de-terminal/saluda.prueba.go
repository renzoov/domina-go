package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"strings"
	"testing"
)

func ejecutar(args []string, salida, errores io.Writer) int {
	fs := flag.NewFlagSet("saludar", flag.ContinueOnError)
	fs.SetOutput(errores)
	grito := fs.Bool("grito", false, "en mayúsculas")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(errores, "error: falta el nombre")
		return 1
	}
	texto := "Hola, " + fs.Arg(0)
	if *grito {
		texto = strings.ToUpper(texto)
	}
	fmt.Fprintln(salida, texto)
	return 0
}

func TestEjecutar(t *testing.T) {
	casos := []struct {
		nombre          string
		args            []string
		codigo          int
		salida, errores string
	}{
		{"normal", []string{"Ana"}, 0, "Hola, Ana\n", ""},
		{"a gritos", []string{"-grito", "Ana"}, 0, "HOLA, ANA\n", ""},
		{"sin nombre", nil, 1, "", "error: falta el nombre\n"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var salida, errores bytes.Buffer
			codigo := ejecutar(c.args, &salida, &errores)
			if codigo != c.codigo || salida.String() != c.salida || errores.String() != c.errores {
				t.Errorf("= %d, %q, %q", codigo, salida.String(), errores.String())
			}
		})
	}
}
