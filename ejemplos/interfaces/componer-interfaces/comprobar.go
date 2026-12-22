package main

import (
	"fmt"
	"io"
)

type Disco struct{}

func (*Disco) Close() error { return nil }

var _ io.Closer = (*Disco)(nil)

func main() {
	fmt.Println("si compila, cumple")
}
