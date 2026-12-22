package main

import (
	"fmt"
	"strings"
)

func main() {
	platos := []string{"Sopa", "Arroz", "Fruta"}
	var b strings.Builder

	// Escribe en b

	fmt.Print(b.String(), len(platos), " platos\n")
}
