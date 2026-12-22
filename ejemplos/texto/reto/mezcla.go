package main

import (
	"fmt"
	"strings"
)

func main() {
	k, v, ok := strings.Cut("tema = oscuro", "=")
	fmt.Printf("%q %q %t\n", k, strings.TrimSpace(v), ok)
}
