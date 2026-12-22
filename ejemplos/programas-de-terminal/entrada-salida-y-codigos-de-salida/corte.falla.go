package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("esto no se verá")
	fmt.Println("salgo")
	os.Exit(3)
}
