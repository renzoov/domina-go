package main

import "fmt"

func main() {
	canal := make(chan int)
	canal <- 5
	fmt.Println(<-canal)
}
