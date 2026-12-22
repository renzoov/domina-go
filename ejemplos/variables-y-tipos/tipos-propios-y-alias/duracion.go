package main

import (
	"fmt"
	"time"
)

func main() {
	espera := 90 * time.Second
	fmt.Println(espera)
	fmt.Println(int64(espera))
}
