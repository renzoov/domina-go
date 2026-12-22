package main

import (
	"fmt"
	"strconv"
)

func main() {
	datos := []string{"1", "dos", "3", "cuatro", ""}
	malos := 0

	for _, d := range datos {
		if _, err := strconv.Atoi(d); err != nil {
			malos++
		}
	}

	fmt.Println(len(datos), "datos,", malos, "malos")
}
