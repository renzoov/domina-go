package main

func ana(a, b chan int) {
	<-a
	b <- 1
}

func main() {
	a, b := make(chan int), make(chan int)
	go ana(a, b)
	<-b
	a <- 1
}
