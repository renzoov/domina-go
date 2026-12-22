package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
)

func contar(r io.Reader) int {
	n := 0
	for s := bufio.NewScanner(r); s.Scan(); {
		n++
	}
	return n
}

func main() {
	fmt.Println(contar(strings.NewReader("a\nb\nc")))
	fmt.Println(contar(bytes.NewBufferString("uno\ndos")))
}
