package main

import "fmt"

type MiError struct{}

func (*MiError) Error() string { return "mal" }

func conTrampa() error {
	var e *MiError
	return e
}

func bien() error {
	return nil
}

func main() {
	fmt.Println("con trampa:", conTrampa() == nil)
	fmt.Println("bien:", bien() == nil)
	fmt.Printf("%T %T\n", conTrampa(), bien())
}
