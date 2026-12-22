package main

import (
	"fmt"
	"strings"
)

func main() {
	var b strings.Builder
	b.WriteString("strings.Builder, ")
	b.WriteString("no strings.StringBuilder")
	fmt.Println(b.String())
}
