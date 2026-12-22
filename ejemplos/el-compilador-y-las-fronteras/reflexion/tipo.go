package main

import (
	"fmt"
	"reflect"
)

type Euros float64

func main() {
	v := reflect.ValueOf(Euros(9.5))
	fmt.Println(v.Type(), v.Kind(), v.Float())
}
