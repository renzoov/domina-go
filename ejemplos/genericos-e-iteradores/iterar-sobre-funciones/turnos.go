package main

import "fmt"

func dos(yield func(string) bool) {
	if !yield("uno") {
		return
	}
	yield("dos")
}

func main() {
	for x := range dos {
		fmt.Println(x)
	}
	fmt.Println("fin")
}
