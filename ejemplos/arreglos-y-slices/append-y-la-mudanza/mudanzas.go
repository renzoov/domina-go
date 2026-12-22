package main

import "fmt"

func main() {
	s := make([]int, 0, 2)
	antes := cap(s)
	for i := range 9 {
		s = append(s, i)
		if cap(s) != antes {
			fmt.Println("mudanza al llegar a", len(s), "elementos: de", antes, "a", cap(s))
			antes = cap(s)
		}
	}
}
