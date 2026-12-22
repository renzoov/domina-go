package main

import "fmt"

func main() {
	switch nivel := 3; nivel {
	case 3:
		fmt.Println("todo lo del 3")
		fallthrough
	case 2:
		fmt.Println("más lo del 2")
	case 1:
		fmt.Println("más lo del 1")
	}
}
