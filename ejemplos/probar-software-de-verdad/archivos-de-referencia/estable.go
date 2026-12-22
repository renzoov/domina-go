package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

func Resumen(ventas map[string]int, hoy time.Time) string {
	var b strings.Builder
	fmt.Fprintln(&b, "Ventas del", hoy.Format(time.DateOnly)) // la hora, desde fuera
	for _, p := range slices.Sorted(maps.Keys(ventas)) {      // un mapa no tiene orden
		fmt.Fprintf(&b, "%-6s%4d\n", p, ventas[p])
	}
	return b.String()
}

func main() {
	fijo := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	fmt.Print(Resumen(map[string]int{"té": 3, "pan": 12}, fijo))
}
