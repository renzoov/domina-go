package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"charm.land/bubbletea/v2"
)

func igual(t *testing.T, dio, espera any) {
	t.Helper()
	if !reflect.DeepEqual(dio, espera) {
		t.Errorf("\nesperaba %v\ny dio    %v", espera, dio)
	}
}

func sin(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func tres() Lista {
	return Lista{Ultimo: 3, Tareas: []Tarea{{1, "pan", false}, {2, "leer", true}, {3, "correr", false}}}
}

func TestPaso1(t *testing.T) {
	t.Run("apunta con números seguidos", func(t *testing.T) {
		var l Lista
		_, err := l.Agregar("  pan ")
		sin(t, err)
		b, err := l.Agregar("leer")
		sin(t, err)
		igual(t, b, Tarea{2, "leer", false})
		igual(t, l.Tareas, []Tarea{{1, "pan", false}, {2, "leer", false}})
	})
	t.Run("no acepta una tarea vacía", func(t *testing.T) {
		var l Lista
		if _, err := l.Agregar("   "); err != ErrVacia || len(l.Tareas) > 0 {
			t.Errorf("dio %v y guardó %v", err, l.Tareas)
		}
	})
	t.Run("marca y desmarca", func(t *testing.T) {
		l := tres()
		sin(t, l.Marcar(1))
		sin(t, l.Marcar(2))
		igual(t, l.Tareas, []Tarea{{1, "pan", true}, {2, "leer", false}, {3, "correr", false}})
	})
	t.Run("borra sin repetir después el número", func(t *testing.T) {
		l := tres()
		sin(t, l.Borrar(3))
		n, err := l.Agregar("nadar")
		sin(t, err)
		igual(t, n.ID, 4)
		igual(t, len(l.Tareas), 3)
	})
	t.Run("avisa si el número no existe", func(t *testing.T) {
		l := tres()
		igual(t, []error{l.Marcar(9), l.Borrar(9)}, []error{ErrNoExiste, ErrNoExiste})
	})
}

func TestPaso2(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "tareas.json")
	t.Run("la primera vez da una lista vacía", func(t *testing.T) {
		l, err := Cargar(ruta)
		sin(t, err)
		igual(t, len(l.Tareas), 0)
	})
	t.Run("lo que guardas es lo que cargas", func(t *testing.T) {
		sin(t, Guardar(ruta, tres()))
		sin(t, Guardar(ruta, tres()))
		l, err := Cargar(ruta)
		sin(t, err)
		igual(t, l, tres())
	})
	t.Run("no deja otros archivos sueltos", func(t *testing.T) {
		es, err := os.ReadDir(filepath.Dir(ruta))
		sin(t, err)
		if len(es) != 1 {
			t.Errorf("hay %d archivos en la carpeta; esperaba 1", len(es))
		}
	})
	t.Run("un archivo dañado es un error, no una lista vacía", func(t *testing.T) {
		mala := filepath.Join(t.TempDir(), "mala.json")
		sin(t, os.WriteFile(mala, []byte(`{"tareas": [`), 0o600))
		if _, err := Cargar(mala); err == nil {
			t.Error("esperaba un error y dio nil: al guardar después, se perdería todo")
		}
	})
}

// orden lanza el programa como en la terminal y da lo que escribe.
func orden(ruta string, args ...string) (string, error) {
	var b strings.Builder
	raiz := Ordenes(ruta)
	raiz.SetArgs(args)
	raiz.SetOut(&b)
	raiz.SetErr(&b)
	err := raiz.Execute()
	return b.String(), err
}

func TestPaso3(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "tareas.json")
	t.Run("agregar une las palabras y dice el número", func(t *testing.T) {
		s, err := orden(ruta, "agregar", "comprar", "pan")
		sin(t, err)
		if !strings.Contains(s, "1") {
			t.Errorf("escribió %q", s)
		}
		_, err = orden(ruta, "agregar", "leer")
		sin(t, err)
	})
	t.Run("ver enseña una línea por tarea", func(t *testing.T) {
		_, err := orden(ruta, "hecha", "2")
		sin(t, err)
		s, err := orden(ruta, "ver")
		sin(t, err)
		igual(t, s, "[ ] 1 comprar pan\n[x] 2 leer\n")
	})
	t.Run("borrar la quita", func(t *testing.T) {
		_, err := orden(ruta, "borrar", "1")
		sin(t, err)
		s, _ := orden(ruta, "ver")
		igual(t, s, "[x] 2 leer\n")
	})
	t.Run("los errores llegan hasta la terminal", func(t *testing.T) {
		if _, err := orden(ruta, "hecha", "9"); !errors.Is(err, ErrNoExiste) {
			t.Errorf("con el 9 dio %v", err)
		}
		for _, args := range [][]string{{"borrar", "dos"}, {"borrar"}, {"agregar"}} {
			if _, err := orden(ruta, args...); err == nil {
				t.Errorf("con %q esperaba un error", args)
			}
		}
	})
}

// pulsa manda teclas a la pantalla, una detrás de otra.
func pulsa(p Pantalla, teclas ...rune) (Pantalla, tea.Cmd) {
	var m tea.Model = p
	var orden tea.Cmd
	for _, k := range teclas {
		msg := tea.KeyPressMsg{Code: k}
		if k > ' ' && k < 127 {
			msg.Text = string(k)
		}
		m, orden = m.Update(msg)
	}
	return m.(Pantalla), orden
}

func TestPaso4(t *testing.T) {
	t.Run("las flechas mueven sin salirse", func(t *testing.T) {
		p, _ := pulsa(Pantalla{Lista: tres()}, tea.KeyDown, tea.KeyDown, tea.KeyDown)
		igual(t, p.Cursor, 2)
		p, _ = pulsa(p, tea.KeyUp, tea.KeyUp, tea.KeyUp)
		igual(t, p.Cursor, 0)
	})
	t.Run("espacio marca la elegida", func(t *testing.T) {
		p, _ := pulsa(Pantalla{Lista: tres()}, tea.KeyDown, tea.KeyDown, tea.KeySpace)
		igual(t, p.Lista.Tareas[2].Hecha, true)
	})
	t.Run("x borra, y el cursor no se queda fuera", func(t *testing.T) {
		p, _ := pulsa(Pantalla{Lista: tres(), Cursor: 2}, 'x')
		igual(t, len(p.Lista.Tareas), 2)
		igual(t, p.Cursor, 1)
	})
	t.Run("con la lista vacía no se rompe", func(t *testing.T) {
		p, _ := pulsa(Pantalla{}, tea.KeyDown, tea.KeySpace, 'x', tea.KeyUp)
		igual(t, p.Cursor, 0)
	})
	t.Run("q sale", func(t *testing.T) {
		if _, orden := pulsa(Pantalla{Lista: tres()}, 'q'); orden == nil {
			t.Error("no devolvió tea.Quit")
		}
	})
}

func TestPaso5(t *testing.T) {
	ve := func(p Pantalla) string { return p.View().Content }
	t.Run("dibuja cada tarea con su marca", func(t *testing.T) {
		s := ve(Pantalla{Lista: tres()})
		for _, l := range []string{"[ ] pan", "[x] leer", "[ ] correr"} {
			if !strings.Contains(s, l) {
				t.Errorf("falta %q en:\n%s", l, s)
			}
		}
	})
	t.Run("la elegida lleva una flecha", func(t *testing.T) {
		s := ve(Pantalla{Lista: tres(), Cursor: 1})
		if !strings.Contains(s, "> [x] leer") || strings.Count(s, ">") != 1 {
			t.Errorf("dibujó:\n%s", s)
		}
	})
	t.Run("dice cuántas van", func(t *testing.T) {
		if s := ve(Pantalla{Lista: tres()}); !strings.Contains(s, "1 de 3") {
			t.Errorf("dibujó:\n%s", s)
		}
	})
	t.Run("sin tareas, lo dice", func(t *testing.T) {
		if s := ve(Pantalla{}); !strings.Contains(s, "No hay tareas") {
			t.Errorf("dibujó: %q", s)
		}
	})
}
