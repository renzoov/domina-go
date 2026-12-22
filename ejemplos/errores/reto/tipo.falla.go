package main

import "fmt"

type MiErr struct{}

func (e *MiErr) Error() string { return "mal" }

func hacer(n int) error {
	if n > 5 {
		return &MiErr{}
	}
	return "demasiado pequeño"
}

func main() {
	fmt.Println(hacer(9))
}
