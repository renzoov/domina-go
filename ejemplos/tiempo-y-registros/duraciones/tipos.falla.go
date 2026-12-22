package main

import (
	"fmt"
	"time"
)

func main() {
	segundos := 3
	base := 2 * time.Second
	espera := segundos * time.Second
	fmt.Println(base, espera)
}
