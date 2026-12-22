package main

import (
	"fmt"
	"strings"
)

func main() {
	var b strings.Builder
	for i := range 3 {
		fmt.Fprint(&b, i, "-")
	}
	fmt.Println(b.String(), b.Len())
}
