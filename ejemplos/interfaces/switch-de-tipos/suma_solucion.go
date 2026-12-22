package main

import (
	"fmt"
	"strconv"
)

func sumar(datos []any) int {
	total := 0
	for _, d := range datos {
		switch v := d.(type) {
		case int:
			total += v
		case string:
			if n, err := strconv.Atoi(v); err == nil {
				total += n
			}
		}
	}
	return total
}

func main() {
	fmt.Println(sumar([]any{1, "20", true, 300, "no"}))
}
