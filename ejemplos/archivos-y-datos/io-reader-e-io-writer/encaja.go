package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func main() {
	var copia bytes.Buffer
	r := io.TeeReader(io.LimitReader(strings.NewReader("abcdefghij"), 4), &copia)
	datos, _ := io.ReadAll(r)
	fmt.Println(string(datos), copia.String())
}
