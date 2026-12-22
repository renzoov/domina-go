package main

import (
	"encoding/json"
	"fmt"

	pb "ejemplos/inventario" // generado desde el .proto

	"google.golang.org/protobuf/proto"
)

func main() {
	p := &pb.Producto{Id: 7, Nombre: "té", Precio: 250}
	b, err := proto.Marshal(p)
	fmt.Printf("%d bytes: % x %v\n", len(b), b, err)

	j, _ := json.Marshal(map[string]any{"id": 7, "nombre": "té", "precio": 250})
	fmt.Println(len(j), "bytes:", string(j))

	var otro pb.Producto
	err = proto.Unmarshal(b, &otro)
	fmt.Println(otro.GetNombre(), otro.GetPrecio(), err)
}
