package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
)

type Venta struct {
	Producto string
	Total    int
}

func Informe(vs []Venta) string {
	orden := slices.Clone(vs)
	sort.Slice(orden, func(i, j int) bool { return orden[i].Total > orden[j].Total })
	s := ""
	for _, v := range orden {
		s += fmt.Sprintf("%s %d\n", v.Producto, v.Total)
	}
	return s
}

var salida string

func main() {
	var vs []Venta
	for i := range 200 {
		vs = append(vs, Venta{fmt.Sprintf("p%03d", i), i * 7919 % 1009})
	}
	reservas := testing.AllocsPerRun(20, func() { salida = Informe(vs) })
	fmt.Println(strings.Join(strings.Split(salida, "\n")[:3], ", "))
	fmt.Println(len(salida), vs[0].Producto, reservas <= 3)
}
