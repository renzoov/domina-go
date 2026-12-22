package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("int8: ", math.MinInt8, math.MaxInt8)
	fmt.Println("uint8:", 0, math.MaxUint8)
	fmt.Println("int32:", math.MinInt32, math.MaxInt32)

	poblacion := 8_200_000_000 // el _ separa cifras
	fmt.Println(poblacion)
}
