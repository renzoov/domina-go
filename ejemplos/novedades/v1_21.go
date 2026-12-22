package main

import (
	"fmt"
	"slices"
)

func main() {
	notas := []int{7, 3, 9}
	//<
	slices.Sort(notas)
	hay := slices.Contains(notas, 9)
	menor := min(notas[0], 5)
	//>
	fmt.Println(notas, hay, menor)
}
