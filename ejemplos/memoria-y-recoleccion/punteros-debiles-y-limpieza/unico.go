package main

import (
	"fmt"
	"strings"
	"unique"
)

func main() {
	a := unique.Make("Madrid")
	b := unique.Make("Mad" + strings.ToLower("RID"))
	fmt.Println(a == b, a.Value())
}
