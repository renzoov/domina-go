package main

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

func Invertir(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}

func cumple(s string) bool {
	i := Invertir(s)
	return utf8.ValidString(i) && Invertir(i) == s
}

func main() {
	for _, s := range []string{"hola", "año", "日本"} {
		fmt.Println(s, cumple(s))
	}
}
