package main

import (
	"fmt"
	"io"
	"strings"
)

func contarErrores(r io.Reader) (int, error) {
	n := 0
	// Recorre las líneas con un bufio.Scanner
	return n, nil
}

func main() {
	registro := "ok\nerror: disco\nok\nerror: red\n"
	fmt.Println(contarErrores(strings.NewReader(registro)))
}
