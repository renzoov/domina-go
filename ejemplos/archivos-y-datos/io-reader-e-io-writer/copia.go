package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	origen := strings.NewReader("Un texto que hace de archivo\n")
	n, err := io.Copy(os.Stdout, origen)
	fmt.Println(n, "bytes,", err)
}
