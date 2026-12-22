package main

import (
	"fmt"
	"reflect"
	"slices"
)

func main() {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}
	fmt.Println(slices.Equal(a, b), reflect.DeepEqual([]int(nil), []int{}))
}
