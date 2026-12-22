package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type Informe struct {
	Lineas   int
	Palabras int
}

func Leer(r io.Reader) (*Informe, error) {
	inf := &Informe{}
	s := bufio.NewScanner(r)
	for s.Scan() {
		inf.Lineas++
		inf.Palabras += len(strings.Fields(s.Text()))
	}
	return inf, s.Err()
}

func main() {
	inf, err := Leer(strings.NewReader("hola mundo\nesto es Go"))
	fmt.Println(inf.Lineas, inf.Palabras, err)
}
