package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, _ := strconv.ParseInt("ff", 16, 64)
	fmt.Println(n, strconv.FormatInt(10, 2))
}
