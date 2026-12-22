package main

import "fmt"

func Partir(hash uint64, grupos uint64) (grupo uint64, h2 uint8) {
	return 0, 0
}

func main() {
	fmt.Println(Partir(0b1011_0000101, 4))
	fmt.Println(Partir(130, 8))
	fmt.Println(Partir(127, 8))
}
