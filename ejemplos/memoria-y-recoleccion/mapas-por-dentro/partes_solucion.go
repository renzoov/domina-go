package main

import "fmt"

func Partir(hash uint64, grupos uint64) (grupo uint64, h2 uint8) {
	return (hash >> 7) % grupos, uint8(hash & 0x7f)
}

func main() {
	fmt.Println(Partir(0b1011_0000101, 4))
	fmt.Println(Partir(130, 8))
	fmt.Println(Partir(127, 8))
}
