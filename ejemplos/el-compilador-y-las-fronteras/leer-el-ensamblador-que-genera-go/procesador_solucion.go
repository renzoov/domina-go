package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Ejecutar(programa string, regs map[string]int) int {
	valor := func(s string) int {
		if n, ok := strings.CutPrefix(s, "$"); ok {
			v, _ := strconv.Atoi(n)
			return v
		}
		return regs[s]
	}
	for linea := range strings.Lines(programa) {
		p := strings.Fields(strings.ReplaceAll(linea, ",", " "))
		switch p[0] {
		case "MOVQ":
			regs[p[2]] = valor(p[1])
		case "ADDQ":
			regs[p[2]] += valor(p[1])
		case "IMULQ":
			regs[p[2]] *= valor(p[1])
		case "RET":
			return regs["AX"]
		}
	}
	return regs["AX"]
}

func main() {
	fmt.Println(Ejecutar("ADDQ BX, AX\nRET", map[string]int{"AX": 2, "BX": 3}))
	fmt.Println(Ejecutar("MOVQ $10, CX\nIMULQ CX, AX\nADDQ $1, AX\nRET\nMOVQ $0, AX", map[string]int{"AX": 4}))
}
