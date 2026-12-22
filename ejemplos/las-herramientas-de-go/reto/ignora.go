package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	nombres := []string{"beto", "ana"}
	slices.Sort(nombres)
	nota := " 18 "
	strings.TrimSpace(nota)
	fmt.Printf("%v %q\n", nombres, nota)
}
