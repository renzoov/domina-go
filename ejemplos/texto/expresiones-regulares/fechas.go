package main

import (
	"fmt"
	"regexp"
)

func main() {
	texto := "Abierto del 2026-12-20 al 2027-01-05."
	re := regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	fmt.Println(re.FindString(texto))
	fmt.Println(re.FindAllString(texto, -1))
}
