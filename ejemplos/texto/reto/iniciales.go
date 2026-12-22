package main

import (
	"fmt"
	"strings"
)

func main() {
	s := ""
	for _, p := range strings.Fields("río de la plata") {
		s += strings.ToUpper(p[:1])
	}
	fmt.Println(s)
}
