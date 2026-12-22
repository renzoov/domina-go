package main

import "fmt"

func plegar[T, R any](l []T, r R, f func(R, T) R) R {
	for _, x := range l {
		r = f(r, x)
	}
	return r
}

func main() {
	fmt.Println(plegar([]string{"a", "bb", "ccc"}, 0, func(n int, s string) int {
		return n + len(s)
	}))
}
