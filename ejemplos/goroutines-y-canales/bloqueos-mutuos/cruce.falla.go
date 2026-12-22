package main

func ana(pan, queso chan string) {
	<-pan
	queso <- "queso"
}

func main() {
	pan, queso := make(chan string), make(chan string)
	go ana(pan, queso)
	<-queso
	pan <- "pan"
}
