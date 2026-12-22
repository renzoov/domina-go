package main

func buscar() string {
	c := make(chan string)
	go func() { c <- "caché" }()
	go func() { c <- "disco" }()
	return <-c
}

func main() {
	buscar()
}
