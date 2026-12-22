package main

import (
	"strconv"
	"strings"
	"testing"
)

func Sumar(s string) int {
	total := 0
	for p := range strings.SplitSeq(s, ",") {
		n, _ := strconv.Atoi(p)
		total += n
	}
	return total
}

func TestSumar(t *testing.T) {
	for entra, want := range map[string]int{"": 0, "7": 7, "1,2": 3, "1,2,30": 33} {
		if got := Sumar(entra); got != want {
			t.Errorf("Sumar(%q) = %d, quería %d", entra, got, want)
		}
	}
}
