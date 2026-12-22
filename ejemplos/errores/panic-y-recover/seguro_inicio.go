package main

import "fmt"

func ejecutar(tarea func()) (err error) {
	tarea()
	return nil
}

func main() {
	fmt.Println(ejecutar(func() {}))
	fmt.Println(ejecutar(func() { panic("índice malo") }))
	fmt.Println("sigo en pie")
}
