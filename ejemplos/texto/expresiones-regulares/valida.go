package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`^\d{3}$`)
	fmt.Println(re.MatchString("123"), re.MatchString("1234"))
}
