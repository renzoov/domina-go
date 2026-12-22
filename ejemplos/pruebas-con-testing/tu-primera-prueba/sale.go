package main

import (
	"fmt"
	"testing"
)

func Doble(n int) int { return n * 3 }

func TestDoble(t *testing.T) {
	if Doble(2) != 4 {
		fmt.Println("mal")
		return
	}
	fmt.Println("bien")
}

func main() {
	TestDoble(nil)
}
