package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	origen := strings.NewReader("Hola desde un texto\n")
	n, err := io.Copy(os.Stdout, origen)
	fmt.Println(n, "bytes, error:", err)
}
