package main

import (
	"fmt"
	"strconv"
	"testing"
)

func Unir(ns []int) string {
	b := make([]byte, 0, 8*len(ns))
	for i, n := range ns {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, int64(n), 10)
	}
	return string(b)
}

var salida string

func main() {
	ns := []int{100, 200, 300, 400, 500, 600, 700, 800}
	reservas := testing.AllocsPerRun(100, func() { salida = Unir(ns) })
	fmt.Println(salida, reservas <= 2)
}
