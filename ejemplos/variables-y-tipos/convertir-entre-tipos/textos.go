package main

import (
	"fmt"
	"strconv"
)

func main() {
	edad := 31
	fmt.Println("Edad: " + strconv.Itoa(edad))
	fmt.Println(fmt.Sprint(edad) + " años")
}
