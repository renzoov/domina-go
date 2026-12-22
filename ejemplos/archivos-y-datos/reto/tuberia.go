package main

import (
	"bytes"
	"fmt"
	"io"
)

func main() {
	var b bytes.Buffer
	w := io.MultiWriter(&b, io.Discard)
	fmt.Fprint(w, "hola")
	r := io.LimitReader(&b, 2)
	datos, _ := io.ReadAll(r)
	fmt.Println(string(datos), b.Len())
}
