package main

import (
	"fmt"
	"strings"
)

func main() {
	entrada := " pan, café ,té "
	var limpios []string
	for _, p := range strings.Split(entrada, ",") {
		limpios = append(limpios, strings.TrimSpace(p))
	}
	fmt.Println(strings.Join(limpios, " / "))
}
