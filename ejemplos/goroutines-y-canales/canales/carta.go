package main

import (
	"fmt"
	"time"
)

func cartero(canal chan string) {
	canal <- "carta"
}

func main() {
	canal := make(chan string)
	go cartero(canal)
	time.Sleep(time.Second)
	fmt.Println(<-canal)
}
