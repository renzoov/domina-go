package main

import (
	"bytes"
	"fmt"
	"sync"
)

func main() {
	hojas := sync.Pool{New: func() any { return new(bytes.Buffer) }}
	a := new(bytes.Buffer)
	a.WriteString("uno")
	hojas.Put(a)
	b := a
	b.WriteString("dos")
	fmt.Println(b.String())
}
