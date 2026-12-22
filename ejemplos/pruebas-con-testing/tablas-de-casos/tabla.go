package main

import (
	"fmt"
	"unicode/utf8"
)

func Largo(s string) int { return utf8.RuneCountInString(s) }

func main() {
	casos := []struct {
		texto string
		want  int
	}{
		{"go", 2},
		{"año", 3},
		{"", 1},
	}
	for _, c := range casos {
		if got := Largo(c.texto); got != c.want {
			fmt.Printf("Largo(%q) = %d, quería %d\n", c.texto, got, c.want)
		}
	}
}
