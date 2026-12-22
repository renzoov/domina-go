package main

import "fmt"

func main() {
	mapa := map[[2]int]string{
		{0, 0}: "casa",
		{3, 1}: "pozo",
	}
	x, y := 3, 1
	fmt.Println(mapa[[2]int{x, y}])
}
