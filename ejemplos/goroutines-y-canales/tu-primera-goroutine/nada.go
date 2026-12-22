package main

import (
	"fmt"
	"time"
)

func main() {
	go fmt.Println("hola")
	time.Sleep(100 * time.Millisecond)
	fmt.Println("fin")
}
