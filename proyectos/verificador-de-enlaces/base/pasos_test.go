package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func igual(t *testing.T, dio, espera any) {
	t.Helper()
	if !reflect.DeepEqual(dio, espera) {
		t.Errorf("\nesperaba %v\ny dio    %v", espera, dio)
	}
}

func TestPaso1(t *testing.T) {
	base, _ := url.Parse("https://go.dev/doc/")
	saca := func(t *testing.T, html string, espera ...string) {
		t.Helper()
		e, err := Enlaces(strings.NewReader(html), base)
		if err != nil {
			t.Fatal(err)
		}
		igual(t, e, espera)
	}
	t.Run("saca los enlaces en orden", func(t *testing.T) {
		saca(t, `<p><a href="https://a.com/x">uno</a> y <a class="b" href='https://b.com/'>dos</a></p>`, "https://a.com/x", "https://b.com/")
	})
	t.Run("completa los que van a medias", func(t *testing.T) {
		saca(t, `<a href="/blog"></a><a href="faq"></a><a href="//x.org/a"></a>`, "https://go.dev/blog", "https://go.dev/doc/faq", "https://x.org/a")
	})
	t.Run("quita la almohadilla y los repetidos", func(t *testing.T) {
		saca(t, `<a href="/a#uno"></a><a href="/a#dos"></a><a href="/a"></a>`, "https://go.dev/a")
	})
	t.Run("codifica las tildes tras la ?", func(t *testing.T) {
		saca(t, `<a href="/buscar?q=año nuevo"></a>`, "https://go.dev/buscar?q=a%C3%B1o+nuevo")
	})
	t.Run("descarta lo que no es una web", func(t *testing.T) {
		saca(t, `<a href="mailto:a@b.c"></a><a href="tel:123"></a><a href="javascript:x()"></a><a name="z"></a><link href="/estilo.css">`)
	})
}

// web es un servidor de prueba. Cuenta las visitas a cada página.
func web(t *testing.T, paginas map[string]string) (*httptest.Server, func(string) int) {
	var m sync.Mutex
	visitas := map[string]int{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.Lock()
		visitas[r.URL.Path]++
		m.Unlock()
		texto, ok := paginas[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if destino, ok := strings.CutPrefix(texto, "ir a "); ok {
			http.Redirect(w, r, destino, http.StatusFound)
			return
		}
		if strings.HasSuffix(r.URL.Path, ".txt") {
			w.Header().Set("Content-Type", "text/plain")
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		fmt.Fprint(w, texto)
	}))
	t.Cleanup(s.Close)
	return s, func(p string) int { m.Lock(); defer m.Unlock(); return visitas[p] }
}

func TestPaso2(t *testing.T) {
	s, _ := web(t, map[string]string{"/": `<a href="/a">a</a>`, "/notas.txt": `<a href="/a">a</a>`, "/viejo": "ir a /casa/nuevo", "/casa/nuevo": `<a href="b">b</a>`})
	visita := func(ruta string) Pagina { return Visitar(t.Context(), s.Client(), s.URL+ruta) }
	t.Run("da el código y los enlaces", func(t *testing.T) {
		p := visita("/")
		igual(t, p, Pagina{URL: s.URL + "/", Codigo: 200, Enlaces: []string{s.URL + "/a"}})
	})
	t.Run("una página que falta da 404", func(t *testing.T) {
		if p := visita("/nada"); p.Codigo != 404 || !p.Rota() {
			t.Errorf("dio %+v", p)
		}
	})
	t.Run("solo busca enlaces en HTML", func(t *testing.T) {
		if p := visita("/notas.txt"); p.Codigo != 200 || len(p.Enlaces) != 0 {
			t.Errorf("dio %+v", p)
		}
	})
	t.Run("tras una redirección completa bien los enlaces", func(t *testing.T) {
		igual(t, visita("/viejo").Enlaces, []string{s.URL + "/casa/b"})
	})
	t.Run("si nadie responde, da un error", func(t *testing.T) {
		if p := Visitar(t.Context(), s.Client(), "http://127.0.0.1:1/"); p.Err == nil || p.Codigo != 0 {
			t.Errorf("dio %+v", p)
		}
	})
	t.Run("respeta la cancelación", func(t *testing.T) {
		ctx, cancelar := context.WithCancel(t.Context())
		cancelar()
		if p := Visitar(ctx, s.Client(), s.URL+"/"); !errors.Is(p.Err, context.Canceled) {
			t.Errorf("dio %v", p.Err)
		}
	})
}

func recorre(t *testing.T, s *httptest.Server, trabajadores int) []Pagina {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	ps, err := Recorrer(ctx, s.Client(), s.URL+"/", trabajadores)
	if err != nil {
		t.Fatal("no terminó en 5 segundos: ", err)
	}
	return ps
}

func TestPaso3(t *testing.T) {
	t.Run("llega a todas las páginas y se para", func(t *testing.T) {
		s, visitas := web(t, map[string]string{"/": `<a href="/a"></a><a href="/b"></a>`, "/a": `<a href="/"></a><a href="/c"></a>`, "/b": `<a href="/c"></a><a href="/a"></a>`, "/c": `<a href="/mal"></a>`})
		var rutas []string
		for _, p := range recorre(t, s, 3) {
			rutas = append(rutas, strings.TrimPrefix(p.URL, s.URL))
		}
		slices.Sort(rutas)
		igual(t, rutas, []string{"/", "/a", "/b", "/c", "/mal"})
		for _, r := range rutas {
			if n := visitas(r); n != 1 {
				t.Errorf("visitó %s %d veces", r, n)
			}
		}
	})
	t.Run("recuerda en qué página estaba el enlace", func(t *testing.T) {
		s, _ := web(t, map[string]string{"/": `<a href="/a"></a>`, "/a": `<a href="/mal"></a>`})
		for _, p := range recorre(t, s, 2) {
			if strings.HasSuffix(p.URL, "/mal") && p.Desde == s.URL+"/a" && p.Codigo == 404 {
				return
			}
		}
		t.Error("no aparece /mal con su 404 y su página")
	})
	t.Run("no se pasea por otras webs", func(t *testing.T) {
		otra, visitas := web(t, map[string]string{"/fuera": `<a href="/dentro"></a>`, "/dentro": ""})
		s, _ := web(t, map[string]string{"/": `<a href="` + otra.URL + `/fuera"></a>`})
		igual(t, len(recorre(t, s, 2)), 2)
		igual(t, visitas("/dentro"), 0)
	})
	t.Run("un trabajador basta para una página con 50 enlaces", func(t *testing.T) {
		paginas := map[string]string{}
		var b strings.Builder
		for i := range 50 {
			fmt.Fprintf(&b, `<a href="/p%d"></a>`, i)
			paginas[fmt.Sprint("/p", i)] = `<a href="/"></a>`
		}
		paginas["/"] = b.String()
		s, _ := web(t, paginas)
		igual(t, len(recorre(t, s, 1)), 51)
	})
	t.Run("al cancelar, termina con un error", func(t *testing.T) {
		s, _ := web(t, map[string]string{"/": `<a href="/a"></a>`, "/a": ""})
		ctx, cancelar := context.WithCancel(t.Context())
		cancelar()
		if _, err := Recorrer(ctx, s.Client(), s.URL+"/", 2); !errors.Is(err, context.Canceled) {
			t.Errorf("dio %v", err)
		}
	})
}

func TestPaso4(t *testing.T) {
	ok := Pagina{URL: "http://w/", Codigo: 200}
	a := Pagina{URL: "http://w/mal", Desde: "http://w/a", Codigo: 404}
	b := Pagina{URL: "http://w/peor", Desde: "http://w/", Err: errors.New("sin conexión")}
	c := Pagina{URL: "http://w/otra", Desde: "http://w/a", Codigo: 500}
	t.Run("agrupa por página", func(t *testing.T) {
		igual(t, Informe([]Pagina{ok, a, b, c}), "En http://w/\n  no responde: http://w/peor\nEn http://w/a\n  404: http://w/mal\n  500: http://w/otra\n4 direcciones, 3 rotas\n")
	})
	t.Run("si todo va bien, lo dice", func(t *testing.T) { igual(t, Informe([]Pagina{ok}), "1 direcciones y ningún enlace roto\n") })
	t.Run("no cambia la lista que recibe", func(t *testing.T) {
		ps := []Pagina{ok, a, b, c}
		Informe(ps)
		igual(t, []string{ps[0].URL, ps[1].URL, ps[2].URL, ps[3].URL}, []string{ok.URL, a.URL, b.URL, c.URL})
	})
}
