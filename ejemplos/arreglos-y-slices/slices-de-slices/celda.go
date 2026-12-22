package main

import "fmt"

func main() {
	t := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(t[1][0], len(t), len(t[0]))
}
