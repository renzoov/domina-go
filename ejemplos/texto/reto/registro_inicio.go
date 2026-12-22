package main

import (
	"fmt"
	"strings"
)

func main() {
	registro := "pan;12\n Café ;5\nmal\nté;x\nqueso;103"
	total := 0

	for _, linea := range strings.Split(registro, "\n") {
		fmt.Println(linea)
	}
	fmt.Println("total", total)
}
