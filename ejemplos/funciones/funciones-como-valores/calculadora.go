package main

import "fmt"

func main() {
	operaciones := map[string]func(int, int) int{
		"+": func(a, b int) int { return a + b },
		"-": func(a, b int) int { return a - b },
	}
	fmt.Println(operaciones["+"](7, 5))
	fmt.Println(operaciones["-"](7, 5))
}
