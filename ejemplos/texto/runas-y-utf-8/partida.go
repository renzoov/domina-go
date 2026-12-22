package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "año"
	fmt.Println(s[:2] == "añ", s[:3] == "añ")
	fmt.Println(utf8.ValidString(s[:2]))
}
