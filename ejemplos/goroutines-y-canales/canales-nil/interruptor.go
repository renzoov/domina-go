package main

import "fmt"

func main() {
	salida := make(chan string, 1)
	cola := []string{}
	intenta := func() {
		var envia chan string // apagado
		var primero string
		if len(cola) > 0 {
			envia, primero = salida, cola[0] // encendido
		}
		select {
		case envia <- primero:
			fmt.Println("enviado", primero)
		default:
			fmt.Println("nada que enviar")
		}
	}
	intenta()
	cola = append(cola, "foto")
	intenta()
}
