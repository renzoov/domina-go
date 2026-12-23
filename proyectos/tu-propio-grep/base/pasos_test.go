package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func igual(t *testing.T, dio, espera any) {
	t.Helper()
	if !reflect.DeepEqual(dio, espera) {
		t.Errorf("\nesperaba %v\ny dio    %v", espera, dio)
	}
}

// carpeta crea archivos de prueba. Los nombres llevan barras normales.
func carpeta(t *testing.T, archivos map[string]string) string {
	t.Helper()
	raiz := t.TempDir()
	for nombre, texto := range archivos {
		ruta := filepath.Join(raiz, filepath.FromSlash(nombre))
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return raiz
}

func TestPaso1(t *testing.T) {
	const poema = "El mar\nLa luna y el mar\nNada\n"
	buscar := func(t *testing.T, texto string, sinCaso bool, espera ...Hallazgo) {
		t.Helper()
		h, err := Buscar(strings.NewReader(poema), texto, sinCaso)
		if err != nil {
			t.Fatal(err)
		}
		igual(t, h, espera)
	}
	t.Run("encuentra las líneas y su número", func(t *testing.T) {
		buscar(t, "mar", false, Hallazgo{1, "El mar"}, Hallazgo{2, "La luna y el mar"})
	})
	t.Run("distingue mayúsculas", func(t *testing.T) { buscar(t, "la", false) })
	t.Run("con sinCaso no las distingue", func(t *testing.T) { buscar(t, "LUNA", true, Hallazgo{2, "La luna y el mar"}) })
	t.Run("aguanta una línea de 1 MB", func(t *testing.T) {
		larga := strings.Repeat("x", 1<<20) + "aquí"
		h, err := Buscar(strings.NewReader(larga), "aquí", false)
		if err != nil || len(h) != 1 {
			t.Errorf("encontró %d líneas, error: %v", len(h), err)
		}
	})
	t.Run("avisa si la lectura falla", func(t *testing.T) {
		roto := errors.New("disco roto")
		if _, err := Buscar(io.MultiReader(strings.NewReader("a\n"), falla{roto}), "a", false); !errors.Is(err, roto) {
			t.Errorf("esperaba «disco roto» y dio %v", err)
		}
	})
}

type falla struct{ err error }

func (f falla) Read([]byte) (int, error) { return 0, f.err }

func TestPaso2(t *testing.T) {
	raiz := carpeta(t, map[string]string{"nota.txt": "uno\ndos\n", "foto.png": "PNG\x00\x01 dos", "vacio.txt": "", "largo.txt": strings.Repeat("a", 511) + "dos\n"})
	t.Run("busca en un archivo", func(t *testing.T) {
		h, err := EnArchivo(filepath.Join(raiz, "nota.txt"), "dos", false)
		if err != nil {
			t.Fatal(err)
		}
		igual(t, h, []Hallazgo{{2, "dos"}})
	})
	t.Run("se salta los binarios", func(t *testing.T) {
		h, err := EnArchivo(filepath.Join(raiz, "foto.png"), "dos", false)
		if len(h) != 0 || err != nil {
			t.Errorf("dio %v, error: %v", h, err)
		}
	})
	t.Run("no pierde lo que leyó para mirar", func(t *testing.T) {
		h, err := EnArchivo(filepath.Join(raiz, "largo.txt"), "ados", false)
		if len(h) != 1 || err != nil {
			t.Errorf("encontró %d líneas, error: %v", len(h), err)
		}
	})
	t.Run("un archivo vacío no es un error", func(t *testing.T) {
		if h, err := EnArchivo(filepath.Join(raiz, "vacio.txt"), "dos", false); len(h) != 0 || err != nil {
			t.Errorf("dio %v, error: %v", h, err)
		}
	})
	t.Run("si no existe, da un error", func(t *testing.T) {
		if _, err := EnArchivo(filepath.Join(raiz, "nada.txt"), "dos", false); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("dio %v", err)
		}
	})
}

func TestPaso3(t *testing.T) {
	raiz := carpeta(t, map[string]string{"b.txt": "", "a/uno.go": "", "a/x/dos.go": "", ".git/config": "", "a/.oculta/no.txt": "", ".perfil": ""})
	rutas, err := Archivos(raiz)
	cortas := map[string]bool{}
	for _, r := range rutas {
		c, _ := filepath.Rel(raiz, r)
		cortas[filepath.ToSlash(c)] = true
	}
	t.Run("entra en las subcarpetas", func(t *testing.T) {
		if err != nil || !cortas["b.txt"] || !cortas["a/uno.go"] || !cortas["a/x/dos.go"] {
			t.Errorf("dio %v, error: %v", rutas, err)
		}
	})
	t.Run("no entra en las carpetas ocultas", func(t *testing.T) {
		if len(rutas) == 0 || cortas[".git/config"] || cortas["a/.oculta/no.txt"] {
			t.Errorf("dio %v", rutas)
		}
	})
	t.Run("la carpeta inicial puede ser oculta", func(t *testing.T) {
		rutas, err := Archivos(filepath.Join(raiz, ".git"))
		if len(rutas) != 1 || err != nil {
			t.Errorf("dio %v, error: %v", rutas, err)
		}
	})
	t.Run("si no existe, da un error", func(t *testing.T) {
		if _, err := Archivos(filepath.Join(raiz, "nada")); err == nil {
			t.Error("esperaba un error y dio nil")
		}
	})
}

func TestPaso4(t *testing.T) {
	var rutas []string
	for i := range 8 {
		rutas = append(rutas, fmt.Sprint("archivo", i))
	}
	t.Run("los resultados salen en orden", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			rs := Repartir(rutas, 4, func(ruta string) ([]Hallazgo, error) {
				time.Sleep(time.Duration('9'-ruta[7]) * time.Second) // el primero es el que más tarda
				return []Hallazgo{{1, ruta}}, nil
			})
			if len(rs) != 8 {
				t.Fatalf("esperaba 8 resultados y dio %d", len(rs))
			}
			for i, r := range rs {
				if r.Ruta != rutas[i] || len(r.Hallazgos) != 1 || r.Hallazgos[0].Texto != rutas[i] {
					t.Errorf("en el puesto %d está %q", i, r.Ruta)
				}
			}
		})
	})
	t.Run("4 trabajadores tardan la cuarta parte", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var ahora, tope atomic.Int32
			inicio := time.Now()
			Repartir(rutas, 4, func(string) ([]Hallazgo, error) {
				tope.Store(max(tope.Load(), ahora.Add(1)))
				time.Sleep(time.Second)
				ahora.Add(-1)
				return nil, nil
			})
			if d := time.Since(inicio); d != 2*time.Second {
				t.Errorf("8 archivos de 1 s tardaron %v; esperaba 2 s", d)
			}
			if tope.Load() > 4 {
				t.Errorf("hubo %d a la vez", tope.Load())
			}
		})
	})
	t.Run("un fallo no para a los demás", func(t *testing.T) {
		rs := Repartir(rutas, 2, func(ruta string) ([]Hallazgo, error) {
			if ruta == "archivo3" {
				return nil, os.ErrPermission
			}
			return nil, nil
		})
		if len(rs) != 8 || rs[3].Err != os.ErrPermission || rs[4].Err != nil {
			t.Errorf("dio %v", rs)
		}
	})
}

func TestPaso5(t *testing.T) {
	raiz := carpeta(t, map[string]string{"a.txt": "Go es rápido\nnada\n", "b.txt": "me gusta go\n"})
	corre := func(args ...string) (int, string, string) {
		var s, e strings.Builder
		c := Ejecutar(args, &s, &e)
		return c, s.String(), e.String()
	}
	a, b := filepath.Join(raiz, "a.txt"), filepath.Join(raiz, "b.txt")
	t.Run("escribe ruta, línea y texto", func(t *testing.T) {
		c, s, _ := corre("Go", raiz)
		igual(t, s, a+":1: Go es rápido\n")
		igual(t, c, 0)
	})
	t.Run("entiende -i", func(t *testing.T) {
		_, s, _ := corre("-i", "-j", "2", "go", raiz)
		igual(t, s, a+":1: Go es rápido\n"+b+":1: me gusta go\n")
	})
	t.Run("si no encuentra nada, sale con 1", func(t *testing.T) {
		c, s, _ := corre("rust", raiz)
		igual(t, c, 1)
		igual(t, s, "")
	})
	t.Run("sin texto o con una carpeta falsa, sale con 2", func(t *testing.T) {
		for _, args := range [][]string{{}, {"go", filepath.Join(raiz, "nada")}, {"-j", "0", "go", raiz}, {"-z"}} {
			if c, _, e := corre(args...); c != 2 || e == "" {
				t.Errorf("con %q salió con %d y el error %q", args, c, e)
			}
		}
	})
}
