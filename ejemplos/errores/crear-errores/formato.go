package main

import "fmt"

func main() {
	err := fmt.Errorf("asiento %d%s ocupado", 12, "B")
	fmt.Println(err)
}
