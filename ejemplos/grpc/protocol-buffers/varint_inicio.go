package main

import "fmt"

func varint(n uint64) []byte {
	return []byte{byte(n)}
}

func main() {
	for _, n := range []uint64{1, 127, 128, 300} {
		fmt.Printf("%d → % x\n", n, varint(n))
	}
}
