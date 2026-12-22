package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func atender(c net.Conn) {
	defer c.Close()
	s := bufio.NewScanner(c)
	for s.Scan() {
		if s.Text() == "adiós" {
			return
		}
		fmt.Fprintln(c, strings.ToUpper(s.Text()))
	}
}

func main() {
	aqui, alla := net.Pipe() // dos extremos, sin red
	go atender(alla)
	r := bufio.NewReader(aqui)
	for _, t := range []string{"hola", "go", "adiós"} {
		fmt.Fprintln(aqui, t)
		linea, err := r.ReadString('\n')
		fmt.Printf("%q %v\n", linea, err)
	}
}
