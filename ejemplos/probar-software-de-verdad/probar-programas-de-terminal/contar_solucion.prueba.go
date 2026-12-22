package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func ejecutar(args []string, entrada io.Reader, salida, errores io.Writer) int {
	if len(args) != 1 || args[0] != "-l" {
		fmt.Fprintln(errores, "uso: contar -l")
		return 2
	}
	n := 0
	for s := bufio.NewScanner(entrada); s.Scan(); {
		n++
	}
	fmt.Fprintln(salida, n)
	return 0
}

func TestEjecutar(t *testing.T) {
	var salida, errores bytes.Buffer
	codigo := ejecutar([]string{"-l"}, strings.NewReader("a\nb\n"), &salida, &errores)
	if codigo != 0 || salida.String() != "2\n" || errores.Len() != 0 {
		t.Errorf("código %d, salida %q, errores %q", codigo, salida.String(), errores.String())
	}
}
