package main

import "fmt"

type Contador struct{ total int }

func (c *Contador) Write(p []byte) (int, error) {
	c.total += len(p)
	return len(p), nil
}

func main() {
	var c Contador
	fmt.Fprint(&c, "hola")
	fmt.Fprint(&c, " mundo")
	fmt.Println(c.total)
}
