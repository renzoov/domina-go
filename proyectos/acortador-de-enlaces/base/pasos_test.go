package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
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

func abre(t *testing.T) *Almacen {
	t.Helper()
	a, err := Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	sin(t, err)
	t.Cleanup(func() { a.Cerrar() })
	return a
}

// mete guarda un enlace sin pasar por Guardar.
func mete(t *testing.T, a *Almacen, codigo, dir string) {
	t.Helper()
	_, err := a.db.Exec(`INSERT INTO enlaces (codigo, url) VALUES (?, ?)`, codigo, dir)
	sin(t, err)
}

func TestPaso1(t *testing.T) {
	t.Run("el código tiene seis letras de la lista", func(t *testing.T) {
		for range 200 {
			c := Codigo()
			if len(c) != 6 || strings.Trim(c, letras) != "" {
				t.Fatalf("dio %q", c)
			}
		}
	})
	t.Run("no se repite y usa todas las letras", func(t *testing.T) {
		vistos, usadas := map[string]bool{}, map[rune]bool{}
		for range 2000 {
			c := Codigo()
			vistos[c] = true
			for _, r := range c {
				usadas[r] = true
			}
		}
		if len(vistos) < 1995 || len(usadas) != len(letras) {
			t.Errorf("de 2000 códigos, %d distintos, con %d letras de %d", len(vistos), len(usadas), len(letras))
		}
	})
	t.Run("acepta http y https", func(t *testing.T) {
		d, err := Validar("  https://go.dev/doc?a=1 ")
		sin(t, err)
		igual(t, d, "https://go.dev/doc?a=1")
	})
	t.Run("rechaza lo demás", func(t *testing.T) {
		for _, d := range []string{"", "go.dev", "javascript:alert(1)", "ftp://a.b/c", "https://", "https://a.b/" + strings.Repeat("x", 2000)} {
			if _, err := Validar(d); !errors.Is(err, ErrDireccion) {
				t.Errorf("aceptó %.40q", d)
			}
		}
	})
}

func TestPaso2(t *testing.T) {
	t.Run("guarda y da el código", func(t *testing.T) {
		a := abre(t)
		c, err := a.Guardar(t.Context(), "https://go.dev")
		sin(t, err)
		var dir string
		sin(t, a.db.QueryRow(`SELECT url FROM enlaces WHERE codigo = ?`, c).Scan(&dir))
		igual(t, dir, "https://go.dev")
	})
	t.Run("si el código está ocupado, prueba otro", func(t *testing.T) {
		a := abre(t)
		mete(t, a, "usado1", "https://uno.com")
		salen := []string{"usado1", "usado1", "libre2"}
		a.Inventar = func() string { c := salen[0]; salen = salen[1:]; return c }
		c, err := a.Guardar(t.Context(), "https://dos.com")
		sin(t, err)
		igual(t, c, "libre2")
		var dir string
		sin(t, a.db.QueryRow(`SELECT url FROM enlaces WHERE codigo = 'usado1'`).Scan(&dir))
		igual(t, dir, "https://uno.com")
	})
	t.Run("no insiste para siempre", func(t *testing.T) {
		a := abre(t)
		mete(t, a, "usado1", "https://uno.com")
		veces := 0
		a.Inventar = func() string { veces++; return "usado1" }
		if _, err := a.Guardar(t.Context(), "https://dos.com"); !errors.Is(err, ErrLleno) || veces != 5 {
			t.Errorf("probó %d veces y dio %v", veces, err)
		}
	})
}

func TestPaso3(t *testing.T) {
	a := abre(t)
	mete(t, a, "abc234", "https://go.dev")
	t.Run("da la dirección y cuenta la visita", func(t *testing.T) {
		for range 2 {
			d, err := a.Visitar(t.Context(), "abc234")
			sin(t, err)
			igual(t, d, "https://go.dev")
		}
		n, err := a.Visitas(t.Context(), "abc234")
		sin(t, err)
		igual(t, n, 2)
	})
	t.Run("si no existe, lo dice", func(t *testing.T) {
		_, uno := a.Visitar(t.Context(), "nada22")
		_, dos := a.Visitas(t.Context(), "nada22")
		if !errors.Is(uno, ErrNoExiste) || !errors.Is(dos, ErrNoExiste) {
			t.Errorf("dio %v y %v", uno, dos)
		}
	})
	t.Run("50 visitas a la vez cuentan 50", func(t *testing.T) {
		mete(t, a, "xyz234", "https://go.dev")
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() { a.Visitar(t.Context(), "xyz234") })
		}
		wg.Wait()
		n, err := a.Visitas(t.Context(), "xyz234")
		sin(t, err)
		igual(t, n, 50)
	})
	t.Run("un código con comillas no rompe nada", func(t *testing.T) {
		if _, err := a.Visitar(t.Context(), "x' OR '1'='1"); !errors.Is(err, ErrNoExiste) {
			t.Errorf("dio %v", err)
		}
	})
}

func TestPaso4(t *testing.T) {
	a := abre(t)
	s := Servidor(a)
	pide := func(metodo, ruta, cuerpo string) (*httptest.ResponseRecorder, map[string]any) {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo)))
		var v map[string]any
		json.Unmarshal(w.Body.Bytes(), &v)
		return w, v
	}
	t.Run("crea un enlace y lleva hasta su destino", func(t *testing.T) {
		w, v := pide("POST", "/enlaces", `{"url": "https://go.dev/doc"}`)
		codigo, _ := v["codigo"].(string)
		if w.Code != http.StatusCreated || len(codigo) != 6 {
			t.Fatalf("dio %d %s", w.Code, w.Body)
		}
		w, _ = pide("GET", "/"+codigo, "")
		igual(t, w.Code, http.StatusFound)
		igual(t, w.Header().Get("Location"), "https://go.dev/doc")
		w, v = pide("GET", "/enlaces/"+codigo, "")
		igual(t, w.Code, http.StatusOK)
		igual(t, v["visitas"], 1.0)
	})
	t.Run("los datos malos dan 400", func(t *testing.T) {
		for _, c := range []string{`{"url": "javascript:alert(1)"}`, `{"url"`, ``, `{"url": "https://a.b/` + strings.Repeat("x", 1<<15) + `"}`} {
			if w, v := pide("POST", "/enlaces", c); w.Code != http.StatusBadRequest || v["error"] == nil {
				t.Errorf("con %.30q dio %d %s", c, w.Code, w.Body)
			}
		}
	})
	t.Run("un código que no existe da 404", func(t *testing.T) {
		for _, r := range []string{"/nada22", "/enlaces/nada22"} {
			if w, v := pide("GET", r, ""); w.Code != http.StatusNotFound || v["error"] == nil {
				t.Errorf("%s dio %d %s", r, w.Code, w.Body)
			}
		}
	})
	t.Run("si falla la base, no cuenta detalles", func(t *testing.T) {
		rota := abre(t)
		rota.Cerrar()
		w := httptest.NewRecorder()
		Servidor(rota).ServeHTTP(w, httptest.NewRequest("GET", "/abc234", nil))
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "sql") {
			t.Errorf("dio %d %s", w.Code, w.Body)
		}
	})
}
