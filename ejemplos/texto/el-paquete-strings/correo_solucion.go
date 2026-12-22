package main

import (
	"fmt"
	"strings"
)

func limpiar(correo string) string {
	return strings.ToLower(strings.TrimSpace(correo))
}

func main() {
	fmt.Println("[" + limpiar("  Ana@Correo.COM ") + "]")
}
