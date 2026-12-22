package main

import "fmt"

func main() {
	a, b := make(chan int, 2), make(chan int, 2)
	a <- 1
	a <- 2
	b <- 30
	close(a)
	close(b)
	suma := 0
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			suma += v
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			suma += v
		}
	}
	fmt.Println("suma", suma)
}
