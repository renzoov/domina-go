package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	registro := "pan;12\n Café ;5\nmal\nté;x\nqueso;103"
	total := 0

	for _, linea := range strings.Split(registro, "\n") {
		nombre, texto, ok := strings.Cut(linea, ";")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(texto)
		if err != nil {
			continue
		}
		nombre = strings.ToLower(strings.TrimSpace(nombre))
		fmt.Printf("%-8s%4d\n", nombre, n)
		total += n
	}
	fmt.Println("total", total)
}
