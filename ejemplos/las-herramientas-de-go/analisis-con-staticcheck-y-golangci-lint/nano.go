package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("espero")
	espera := 5
	_ = espera
	time.Sleep(5)
	fmt.Println("sigo")
}
