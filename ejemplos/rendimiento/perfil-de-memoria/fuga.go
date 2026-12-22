package main

import "fmt"

var sesiones = map[string][]byte{}

func atender(usuario string) int {
	datos := make([]byte, 1024)
	sesiones[usuario] = datos
	return len(datos)
}

func main() {
	for i := range 3 {
		atender(fmt.Sprint("u", i))
	}
	fmt.Println(len(sesiones))
}
