package main

import (
	"fmt"
	"strings"
)

func main() {
	frase := "Go es simple. Go es rápido."

	fmt.Println(strings.Contains(frase, "simple"))
	fmt.Println(strings.Count(frase, "Go"))
	fmt.Println(strings.ReplaceAll(frase, "Go", "Esto"))
	fmt.Println(strings.Fields("  uno   dos  "))
}
