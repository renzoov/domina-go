package main

import "fmt"

func main() {
	var tarea func()
	fmt.Println(tarea == nil)
	tarea()
}
