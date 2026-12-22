package main

import (
	"fmt"
	"strings"
)

func main() {
	platos := []string{"Sopa", "Arroz", "Fruta"}
	var b strings.Builder

	for i, p := range platos {
		fmt.Fprintf(&b, "%d. %s\n", i+1, p)
	}

	fmt.Print(b.String(), len(platos), " platos\n")
}
