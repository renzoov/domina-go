package main

import (
	"fmt"
	"uuid"
)

func main() {
	a := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	b, err := uuid.Parse("6BA7B810-9DAD-11D1-80B4-00C04FD430C8")
	fmt.Println(a == b, err)
}
