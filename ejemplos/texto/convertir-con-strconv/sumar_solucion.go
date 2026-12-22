package main

import (
	"fmt"
	"strconv"
)

func main() {
	datos := []string{"10", "abc", "25", "", "7"}
	total := 0

	for _, d := range datos {
		n, err := strconv.Atoi(d)
		if err != nil {
			continue
		}
		total += n
	}

	fmt.Println(len(datos), "datos, total", total)
}
