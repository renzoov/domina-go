package main

import (
	"fmt"
	"strconv"
	"strings"
)

func menor(v string) int {
	_, m, _ := strings.Cut(v, ".")
	n, _ := strconv.Atoi(m)
	return n
}

func ConApoyo(mia, ultima string) bool {
	return menor(mia) >= menor(ultima)-1
}

func main() {
	fmt.Println(ConApoyo("1.27", "1.28"), ConApoyo("1.26", "1.28"))
	fmt.Println(ConApoyo("1.9", "1.10"), ConApoyo("1.9", "1.27"))
}
