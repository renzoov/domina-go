package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	archivo := strings.NewReader("ana 18\nbeto 15\ncaro 20\n") // o el de os.Open
	s := bufio.NewScanner(archivo)
	suma := 0
	for s.Scan() {
		_, nota, _ := strings.Cut(s.Text(), " ")
		n, err := strconv.Atoi(nota)
		if err != nil {
			continue
		}
		suma += n
	}
	if err := s.Err(); err != nil {
		fmt.Println("se cortó:", err)
	}
	fmt.Println("suma", suma)
}
