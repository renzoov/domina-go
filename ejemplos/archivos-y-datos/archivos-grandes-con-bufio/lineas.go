package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	s := bufio.NewScanner(strings.NewReader("ana\n\nbeto"))
	n := 0
	for s.Scan() {
		n++
		fmt.Printf("%d:%q ", n, s.Text())
	}
}
