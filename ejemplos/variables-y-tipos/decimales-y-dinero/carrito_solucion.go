package main

import "fmt"

func main() {
	cafe, pan, jugo := 350, 120, 275
	total := cafe + pan + jugo

	fmt.Printf("%d.%02d\n", total/100, total%100)
}
