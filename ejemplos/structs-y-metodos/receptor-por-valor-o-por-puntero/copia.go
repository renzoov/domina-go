package main

import "fmt"

type Luz struct{ Encendida bool }

func (l Luz) Encender() { l.Encendida = true }

func main() {
	var sala Luz
	sala.Encender()
	fmt.Println(sala.Encendida)
}
