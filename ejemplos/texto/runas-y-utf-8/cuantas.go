package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "piñata"
	fmt.Println(len(s), utf8.RuneCountInString(s))
}
