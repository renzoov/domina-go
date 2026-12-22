package main

import (
	"fmt"
	"regexp"
)

func main() {
	texto := "Mesa 12, llave 4070"
	re := regexp.MustCompile(`\d+`)

	fmt.Println(re.ReplaceAllString(texto, "#"))
}
