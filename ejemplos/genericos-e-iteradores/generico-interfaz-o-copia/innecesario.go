package main

import "fmt"

func saludar[T fmt.Stringer](x T) string { return "Hola, " + x.String() }
func saluda(x fmt.Stringer) string       { return "Hola, " + x.String() }

type N string

func (n N) String() string { return string(n) }

func main() {
	fmt.Println(saludar(N("Ana")) == saluda(N("Ana")))
}
