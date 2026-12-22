package main

import "fmt"

func main() {
	buzon := make(chan string, 3)
	buzon <- "carta"
	buzon <- "postal"
	fmt.Println("guardadas:", len(buzon), "de", cap(buzon))
	fmt.Println(<-buzon)
	fmt.Println(<-buzon)
}
