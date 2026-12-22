package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`(\w+)@(\w+)\.com`)
	m := re.FindStringSubmatch("Escribe a ana@correo.com hoy")
	fmt.Println(m[0])
	fmt.Println(m[1], m[2])
}
