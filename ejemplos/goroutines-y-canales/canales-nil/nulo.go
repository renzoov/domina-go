package main

import "fmt"

func main() {
	var c chan int
	select {
	case v := <-c:
		fmt.Println("recibí", v)
	default:
		fmt.Println(c == nil)
	}
}
