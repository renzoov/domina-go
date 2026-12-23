package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

type Pedido struct {
	Cliente string
	Total   int
}

// Leer da las líneas de un archivo.
func Leer(ruta string) ([]string, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(datos)), "\n"), nil
}

// Partir separa una línea como «Ana=25».
func Partir(linea string) (cliente, total string) {
	cliente, total, _ = strings.Cut(linea, "=")
	return cliente, total
}

// Contiene dice si el nombre está en la lista.
func Contiene(nombres []string, busca string) bool {
	return slices.Contains(nombres, busca)
}

// Ordenar pone primero los pedidos más caros.
func Ordenar(ps []Pedido) {
	slices.SortFunc(ps, func(a, b Pedido) int { return cmp.Compare(b.Total, a.Total) })
}

// Ficha escribe los datos ordenados por su nombre.
func Ficha(datos map[string]any) string {
	var b strings.Builder
	for _, c := range slices.Sorted(maps.Keys(datos)) {
		fmt.Fprintf(&b, "%s: %v\n", c, datos[c])
	}
	return b.String()
}

// Descuento da el 10 %, pero nunca más de 50.
func Descuento(total int) int {
	return min(total/10, 50)
}
