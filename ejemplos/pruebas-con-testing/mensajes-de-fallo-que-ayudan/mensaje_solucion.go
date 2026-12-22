package main

import (
	"fmt"
	"strings"
)

func Recortar(s string) string { return strings.TrimLeft(s, " ") }

func fallo(entra, sale, quiere string) string {
	return fmt.Sprintf("Recortar(%q) = %q, quería %q", entra, sale, quiere)
}

func main() {
	entra, quiere := " pan ", "pan"
	if sale := Recortar(entra); sale != quiere {
		fmt.Println(fallo(entra, sale, quiere))
	}
}
