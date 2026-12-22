package main

import "fmt"

type MiError struct{}

func (*MiError) Error() string { return "mal" }

func revisar() error {
	var e *MiError
	return e
}

func main() {
	fmt.Println(revisar() == nil)
}
