package main

import "fmt"

type Hora struct{ H, M int }

func (h Hora) String() string { return fmt.Sprintf("%02d:%02d", h.H, h.M) }

func main() {
	fmt.Println("Son las", Hora{9, 5})
}
