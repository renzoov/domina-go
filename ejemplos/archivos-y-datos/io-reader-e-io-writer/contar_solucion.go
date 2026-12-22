package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func contarLineas(r io.Reader) (int, error) {
	datos, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	return bytes.Count(datos, []byte("\n")), nil
}

func main() {
	fmt.Println(contarLineas(strings.NewReader("uno\ndos\ntres\n")))
	fmt.Println(contarLineas(bytes.NewReader(nil)))
}
