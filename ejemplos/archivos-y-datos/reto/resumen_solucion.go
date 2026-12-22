package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Linea struct {
	Producto string `json:"producto"`
	Unidades int    `json:"unidades"`
}

func resumir(r io.Reader, w io.Writer) error {
	filas, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return err
	}
	total := map[string]int{}
	for i, f := range filas[1:] {
		n, err := strconv.Atoi(f[1])
		if err != nil {
			return fmt.Errorf("fila %d: %w", i+2, err)
		}
		total[f[0]] += n
	}
	lineas := []Linea{}
	for _, p := range slices.Sorted(maps.Keys(total)) {
		lineas = append(lineas, Linea{p, total[p]})
	}
	return json.NewEncoder(w).Encode(lineas)
}

func main() {
	fmt.Println(resumir(strings.NewReader("producto,unidades\nté,3\npan,2\nté,1\n"), os.Stdout))
	fmt.Println(resumir(strings.NewReader("producto,unidades\npan,dos\n"), os.Stdout))
}
