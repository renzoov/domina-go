package main

import "fmt"

func main() {
	s := make([]string, 0, 3)
	fmt.Println(len(s), cap(s))

	s = append(s, "uno", "dos")
	fmt.Println(len(s), cap(s), s)
}
