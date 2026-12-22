package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func contarErrores(r io.Reader) (int, error) {
	n := 0
	s := bufio.NewScanner(r)
	for s.Scan() {
		if strings.Contains(s.Text(), "error") {
			n++
		}
	}
	return n, s.Err()
}

func main() {
	registro := "ok\nerror: disco\nok\nerror: red\n"
	fmt.Println(contarErrores(strings.NewReader(registro)))
}
