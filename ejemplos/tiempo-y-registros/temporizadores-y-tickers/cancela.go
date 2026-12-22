package main

import (
	"fmt"
	"time"
)

func main() {
	alarma := time.AfterFunc(time.Hour, func() { fmt.Println("¡tarde!") })
	fmt.Println("¿cancelada a tiempo?", alarma.Stop())
}
