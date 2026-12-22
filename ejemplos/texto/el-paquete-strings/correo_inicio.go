package main

import "fmt"

func limpiar(correo string) string {
	return correo
}

func main() {
	fmt.Println("[" + limpiar("  Ana@Correo.COM ") + "]")
}
