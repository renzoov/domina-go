package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`\d+`)
	fmt.Println(re.FindAllString("3 panes, 12 huevos y 1 café", -1))
}
