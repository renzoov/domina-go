package main

import (
	"fmt"
	"strconv"
)

func main() {
	edad := 30
	texto := strconv.Itoa(edad)
	fmt.Println("Edad: " + texto)
	fmt.Println("Edad: " + edad)
}
