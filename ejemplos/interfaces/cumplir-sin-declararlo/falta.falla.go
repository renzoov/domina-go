package main

import "fmt"

type Sonoro interface{ Sonar() string }

type Timbre struct{}
type Piedra struct{}

func (Timbre) Sonar() string { return "ding" }

func tocar(s Sonoro) { fmt.Println(s.Sonar()) }

func main() {
	tocar(Timbre{})
	tocar(Piedra{})
}
