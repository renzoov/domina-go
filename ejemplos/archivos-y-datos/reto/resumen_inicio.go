package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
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
		// Suma f[1] en total[f[0]]. Si no es un número: «fila N: …», contando desde 2.
		_, _ = i, f
	}
	lineas := []Linea{}
	// Una Linea por producto, ordenadas
	_ = total
	return json.NewEncoder(w).Encode(lineas)
}

func main() {
	fmt.Println(resumir(strings.NewReader("producto,unidades\nté,3\npan,2\nté,1\n"), os.Stdout))
	fmt.Println(resumir(strings.NewReader("producto,unidades\npan,dos\n"), os.Stdout))
}
