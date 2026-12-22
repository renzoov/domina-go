package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func ejecutar(entrada io.Reader, salida, errores io.Writer) int {
	s := bufio.NewScanner(entrada)
	lineas := 0
	for s.Scan() {
		lineas++
	}
	return 0
}

func main() {
	fmt.Println(ejecutar(strings.NewReader("hola\nadiós\n"), os.Stdout, os.Stdout))
	fmt.Println(ejecutar(strings.NewReader(""), os.Stdout, os.Stdout))
}
