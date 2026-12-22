package main

import "fmt"

func main() {
	var tareas []func()
	for i := 0; i < 3; i++ {
		tareas = append(tareas, func() { fmt.Print(i, " ") })
	}
	for _, t := range tareas {
		t()
	}
	fmt.Println()
}
