package main

import "fmt"

func main() {
	canal := make(chan int)
	for i := range 10_000 {
		go func() { canal <- i }()
	}
	suma := 0
	for range 10_000 {
		suma += <-canal
	}
	fmt.Println(suma)
}
