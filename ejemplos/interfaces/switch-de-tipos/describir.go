package main

import "fmt"

func describir(x any) string {
	switch v := x.(type) {
	case nil:
		return "nada"
	case int:
		return fmt.Sprint("entero, el doble es ", v*2)
	case string:
		return fmt.Sprint("texto de ", len(v), " bytes")
	case []int:
		return fmt.Sprint("lista de ", len(v))
	default:
		return fmt.Sprintf("no conozco %T", v)
	}
}

func main() {
	for _, x := range []any{21, "hola", []int{1, 2}, nil, true} {
		fmt.Println(describir(x))
	}
}
