package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type Venta struct {
	Producto string
	Total    int
}

func Informe(vs []Venta) string {
	orden := slices.Clone(vs)
	slices.SortFunc(orden, func(a, b Venta) int { return cmp.Compare(b.Total, a.Total) })
	b := make([]byte, 0, 16*len(vs))
	for _, v := range orden {
		b = append(b, v.Producto...)
		b = append(b, ' ')
		b = strconv.AppendInt(b, int64(v.Total), 10)
		b = append(b, '\n')
	}
	return string(b)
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
