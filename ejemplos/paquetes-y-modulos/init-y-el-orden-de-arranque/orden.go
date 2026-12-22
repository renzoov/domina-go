package main

import "fmt"

var a = b + 1
var b = 10

func init() { fmt.Println("init", a, b) }

func main() { fmt.Println("main") }
