package main

import "fmt"

type Lista[T any] []T

func (l Lista[T]) A[U any](f func(T) U) Lista[U] {
	var s Lista[U]
	for _, x := range l {
		s = append(s, f(x))
	}
	return s
}

func main() {
	n := Lista[string]{"sol", "luna"}
	fmt.Println(n.A(func(s string) int { return len(s) }))
}
