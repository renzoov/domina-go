package main

import "fmt"

type Cuenta struct {
	votos map[string]int
}

func main() {
	var c Cuenta
	fmt.Println(c.votos["ana"])
	c.votos["ana"]++
	fmt.Println(c.votos)
}
