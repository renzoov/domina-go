package main

import (
	"fmt"
	"slices"
)

func Acciones(quiero, hay []string) []string {
	var r []string
	for _, x := range quiero {
		if !slices.Contains(hay, x) {
			r = append(r, "crear "+x)
		}
	}
	for _, x := range hay {
		if !slices.Contains(quiero, x) {
			r = append(r, "borrar "+x)
		}
	}
	slices.Sort(r)
	return r
}

func main() {
	fmt.Println(Acciones([]string{"web-1", "web-2", "web-3"}, []string{"web-1", "web-9"}))
	fmt.Println(len(Acciones([]string{"web-1"}, []string{"web-1"})))
}
