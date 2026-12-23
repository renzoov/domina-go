package main

import (
	"fmt"
	"io/ioutil"
	"sort"
	"strings"
)

type Pedido struct {
	Cliente string
	Total   int
}

// Leer da las líneas de un archivo.
func Leer(ruta string) ([]string, error) {
	datos, err := ioutil.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(datos)), "\n"), nil
}

// Partir separa una línea como «Ana=25».
func Partir(linea string) (cliente, total string) {
	i := strings.Index(linea, "=")
	if i < 0 {
		return linea, ""
	}
	return linea[:i], linea[i+1:]
}

// Contiene dice si el nombre está en la lista.
func Contiene(nombres []string, busca string) bool {
	for _, n := range nombres {
		if n == busca {
			return true
		}
	}
	return false
}

// Ordenar pone primero los pedidos más caros.
func Ordenar(ps []Pedido) {
	sort.Slice(ps, func(i, j int) bool { return ps[i].Total > ps[j].Total })
}

// Ficha escribe los datos ordenados por su nombre.
func Ficha(datos map[string]interface{}) string {
	claves := make([]string, 0, len(datos))
	for c := range datos {
		claves = append(claves, c)
	}
	sort.Strings(claves)
	texto := ""
	for i := 0; i < len(claves); i++ {
		texto += fmt.Sprintf("%s: %v\n", claves[i], datos[claves[i]])
	}
	return texto
}

// Descuento da el 10 %, pero nunca más de 50.
func Descuento(total int) int {
	d := total / 10
	if d > 50 {
		d = 50
	}
	return d
}
