package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

func comprimir(texto string) *bytes.Buffer {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write([]byte(texto))
	z.Flush()
	return &b
}

func main() {
	r, _ := gzip.NewReader(comprimir("hola"))
	_, err := io.ReadAll(r)
	fmt.Println(err)
}
