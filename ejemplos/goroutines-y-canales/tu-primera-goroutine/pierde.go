package main

import (
	"fmt"
	"time"
)

func saludar() {
	time.Sleep(time.Second)
	fmt.Println("hola")
}

func main() {
	go saludar()
	fmt.Println("fin")
}
