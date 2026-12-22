package main

import (
	"bufio"
	"fmt"
	"strings"
)

func contar(r *strings.Reader) int {
	n := 0
	for s := bufio.NewScanner(r); s.Scan(); {
		n++
	}
	return n
}

func main() {
	fmt.Println(contar(strings.NewReader("a\nb\nc")))
}
