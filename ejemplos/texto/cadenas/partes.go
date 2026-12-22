package main

import "fmt"

func main() {
	s := "hola"
	fmt.Println(len(s), s[0], s[1:3])
	fmt.Println(s == "hola", s < "zorro")
}
