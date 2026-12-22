package main

import "testing"

func Categoria(edad int) string {
	switch {
	case edad < 12:
		return "niñez"
	case edad < 18:
		return "adolescencia"
	}
	return "adulta"
}

func TestCategoria(t *testing.T) {
	casos := []struct {
		edad int
		want string
	}{
		{5, "niñez"},
		{11, "niñez"},
		{12, "adolescencia"},
		{17, "adolescencia"},
		{18, "adulta"},
	}
	for _, c := range casos {
		if got := Categoria(c.edad); got != c.want {
			t.Errorf("Categoria(%d) = %q, quería %q", c.edad, got, c.want)
		}
	}
}
