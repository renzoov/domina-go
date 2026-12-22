package main

import "fmt"

func ConApoyo(mia, ultima string) bool {
	return mia >= ultima
}

func main() {
	fmt.Println(ConApoyo("1.27", "1.28"), ConApoyo("1.26", "1.28"))
	fmt.Println(ConApoyo("1.9", "1.10"), ConApoyo("1.9", "1.27"))
}
