package main

import "fmt"

func varint(n uint64) []byte {
	var b []byte
	for n >= 0x80 {
		b = append(b, byte(n)|0x80)
		n >>= 7
	}
	return append(b, byte(n))
}

func main() {
	for _, n := range []uint64{1, 127, 128, 300} {
		fmt.Printf("%d → % x\n", n, varint(n))
	}
}
