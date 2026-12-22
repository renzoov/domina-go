package main

import (
	"errors"
	"testing"
)

var ErrNota = errors.New("nota fuera de 1 a 5")

func Media(notas []int) (float64, error) {
	if len(notas) == 0 {
		return 0, nil
	}
	suma := 0
	for _, n := range notas {
		if n < 1 || n > 5 {
			return 0, ErrNota
		}
		suma += n
	}
	return float64(suma) / float64(len(notas)), nil
}

func TestMedia(t *testing.T) {
	casos := []struct {
		nombre string
		notas  []int
		want   float64
		err    error
	}{
		{"normal", []int{2, 4}, 3, nil},
		{"ninguna", nil, 0, nil},
		{"con decimales", []int{4, 5}, 4.5, nil},
		{"fuera", []int{3, 6}, 0, ErrNota},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := Media(c.notas)
			if !errors.Is(err, c.err) || got != c.want {
				t.Errorf("Media(%v) = %v, %v; quería %v, %v", c.notas, got, err, c.want, c.err)
			}
		})
	}
}
