package main

import (
	"fmt"
	"time"
)

func main() {
	reloj := time.NewTicker(time.Second)
	defer reloj.Stop()
	for i := range 3 {
		<-reloj.C
		fmt.Println("tic", i)
	}
}
