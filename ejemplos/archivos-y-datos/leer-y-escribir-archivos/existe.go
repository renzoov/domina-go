package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.ReadFile("no-existe.txt")
	fmt.Println(errors.Is(err, fs.ErrNotExist))
}
