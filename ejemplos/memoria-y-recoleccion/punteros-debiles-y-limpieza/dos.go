package main

import (
	"fmt"
	"runtime"
	"weak"
)

type Foto struct{ Nombre string }

func Nombre(p weak.Pointer[Foto]) string {
	if p.Value() != nil {
		return p.Value().Nombre
	}
	return "ya no está"
}

func main() {
	f := &Foto{"playa"}
	fmt.Println(Nombre(weak.Make(f)))
	runtime.KeepAlive(f)
}
