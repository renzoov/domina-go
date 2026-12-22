package main

import (
	"fmt"
	"unsafe"
)

type Mal struct {
	Activo bool
	Precio int64
	Nuevo  bool
}

type Bien struct {
	Precio int64
	Activo bool
	Nuevo  bool
}

func main() {
	fmt.Println("mal: ", unsafe.Sizeof(Mal{}))
	fmt.Println("bien:", unsafe.Sizeof(Bien{}))
	fmt.Println("Precio empieza en el byte", unsafe.Offsetof(Mal{}.Precio))
}
