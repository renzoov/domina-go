package main

import (
	"fmt"
	"strconv"
	"testing"
)

func Unir(ns []int) string {
	s := ""
	for i, n := range ns {
		if i > 0 {
			s += ","
		}
		s += strconv.Itoa(n)
	}
	return s
}

var salida string

func main() {
	ns := []int{100, 200, 300, 400, 500, 600, 700, 800}
	reservas := testing.AllocsPerRun(100, func() { salida = Unir(ns) })
	fmt.Println(salida, reservas <= 2)
}
