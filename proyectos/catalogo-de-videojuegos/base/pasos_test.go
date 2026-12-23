package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"catalogo/grafo"
	"catalogo/juegos"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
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

type respuesta struct {
	Data   json.RawMessage
	Errors []struct{ Message string }
}

func manda(t *testing.T, h http.Handler, quien, pregunta string) respuesta {
	t.Helper()
	cuerpo, _ := json.Marshal(map[string]string{"query": pregunta})
	r := httptest.NewRequest("POST", "/graphql", strings.NewReader(string(cuerpo)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r.WithContext(ConUsuario(r.Context(), quien)))
	var v respuesta
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("respondió %d %s", w.Code, w.Body)
	}
	return v
}

// pregunta usa tus resolvers con un servidor sencillo, sin el del paso 5.
func pregunta(t *testing.T, a *juegos.Almacen, quien, texto string) respuesta {
	t.Helper()
	s := handler.New(grafo.NewExecutableSchema(grafo.Config{Resolvers: &Raiz{a}}))
	s.AddTransport(transport.POST{})
	return manda(t, ConCargadores(a, s), quien, texto)
}

func dice(t *testing.T, r respuesta, espera string) {
	t.Helper()
	if len(r.Errors) > 0 {
		t.Errorf("dio el error %q", r.Errors[0].Message)
	}
	igual(t, string(r.Data), espera)
}

func TestPaso1(t *testing.T) {
	a := juegos.Nuevo()
	t.Run("da un juego con los campos pedidos", func(t *testing.T) {
		dice(t, pregunta(t, a, "", `{ juego(id: 2) { titulo salida } }`), `{"juego":{"titulo":"Gopher Kart","salida":2024}}`)
	})
	t.Run("si no existe, null y ningún error", func(t *testing.T) {
		dice(t, pregunta(t, a, "", `{ juego(id: 99) { titulo } }`), `{"juego":null}`)
	})
	t.Run("lista los más nuevos, también por género", func(t *testing.T) {
		dice(t, pregunta(t, a, "", `{ juegos(primeros: 2) { id } }`), `{"juegos":[{"id":"5"},{"id":"2"}]}`)
		dice(t, pregunta(t, a, "", `{ juegos(genero: "aventura") { id } }`), `{"juegos":[{"id":"3"},{"id":"1"}]}`)
	})
	t.Run("no deja pedir ni 0 ni 51", func(t *testing.T) {
		for _, n := range []int{0, -1, 51} {
			if _, err := (consultas{a}).Juegos(t.Context(), nil, n); err == nil {
				t.Errorf("con primeros: %d no dio ningún error", n)
			}
		}
	})
	t.Run("si falla la base, sí es un error", func(t *testing.T) {
		rota := juegos.Nuevo()
		rota.Falla = errors.New("sin conexión")
		if _, err := (consultas{rota}).Juego(t.Context(), "1"); err == nil {
			t.Error("la base falló y no lo dijo")
		}
	})
}

func TestPaso2(t *testing.T) {
	a := juegos.Nuevo()
	nombres := func(es []*juegos.Estudio) (s []string) {
		for _, e := range es {
			if e == nil {
				s = append(s, "nada")
			} else {
				s = append(s, e.Nombre)
			}
		}
		return s
	}
	t.Run("da los estudios en el orden pedido", func(t *testing.T) {
		es, _ := LeerEstudios(a)(t.Context(), []string{"c", "a", "b"})
		igual(t, nombres(es), []string{"Marea", "Norte", "Dos Botones"})
	})
	t.Run("el que falta lleva su error, y los demás no", func(t *testing.T) {
		es, errs := LeerEstudios(a)(t.Context(), []string{"a", "zz", "b"})
		igual(t, nombres(es), []string{"Norte", "nada", "Dos Botones"})
		if len(errs) != 3 || errs[0] != nil || errs[1] == nil || errs[2] != nil {
			t.Errorf("los errores son %v", errs)
		}
	})
	t.Run("un juego sin opiniones no es un error", func(t *testing.T) {
		os, errs := LeerOpiniones(a)(t.Context(), []string{"4", "1"})
		if len(os) != 2 || len(os[0]) != 0 || len(os[1]) != 2 || errors.Join(errs...) != nil {
			t.Errorf("dio %v, %v", os, errs)
		}
	})
	t.Run("hace una sola consulta, y avisa si falla", func(t *testing.T) {
		a := juegos.Nuevo()
		LeerEstudios(a)(t.Context(), []string{"a", "b", "c"})
		LeerOpiniones(a)(t.Context(), []string{"1", "2", "3"})
		igual(t, a.Consultas(), []string{"estudios", "opiniones"})
		a.Falla = errors.New("sin conexión")
		_, uno := LeerEstudios(a)(t.Context(), []string{"a"})
		_, dos := LeerOpiniones(a)(t.Context(), []string{"1"})
		if errors.Join(uno...) == nil || errors.Join(dos...) == nil {
			t.Error("la base falló y no lo dijo")
		}
	})
}

func TestPaso3(t *testing.T) {
	a := juegos.Nuevo()
	t.Run("une cada juego con su estudio y sus opiniones", func(t *testing.T) {
		dice(t, pregunta(t, a, "", `{ juego(id: 1) { estudio { nombre pais } opiniones { autor nota } } }`),
			`{"juego":{"estudio":{"nombre":"Norte","pais":"Chile"},"opiniones":[{"autor":"Ana","nota":9},{"autor":"Beto","nota":8}]}}`)
	})
	t.Run("calcula la media, o null", func(t *testing.T) {
		dice(t, pregunta(t, a, "", `{ a: juego(id: 1) { nota } b: juego(id: 4) { nota opiniones { nota } } }`), `{"a":{"nota":8.5},"b":{"nota":null,"opiniones":[]}}`)
	})
	t.Run("seis juegos, tres consultas", func(t *testing.T) {
		a := juegos.Nuevo()
		r := pregunta(t, a, "", `{ juegos { titulo nota estudio { nombre } opiniones { texto } } }`)
		if len(r.Errors) > 0 || !strings.Contains(string(r.Data), "Marea") {
			t.Errorf("dio %s %v", r.Data, r.Errors)
		}
		c := a.Consultas()
		slices.Sort(c)
		igual(t, c, []string{"estudios", "juegos", "opiniones"})
	})
}

func TestPaso4(t *testing.T) {
	a := juegos.Nuevo()
	const buena = `mutation { opinar(entrada: {juego: 4, nota: 6, texto: " Para pensar "}) { autor nota texto } }`
	guardadas := func() int {
		m, _ := a.Opiniones(context.Background(), []string{"4"})
		return len(m["4"])
	}
	falla := func(t *testing.T, quien, texto string) {
		t.Helper()
		r := pregunta(t, a, quien, texto)
		if len(r.Errors) != 1 || guardadas() != 0 {
			t.Errorf("dio %v y hay %d guardadas", r.Errors, guardadas())
		}
	}
	t.Run("sin entrar no se puede opinar", func(t *testing.T) { falla(t, "", buena) })
	t.Run("rechaza notas imposibles y textos vacíos", func(t *testing.T) {
		falla(t, "Ana", `mutation { opinar(entrada: {juego: 4, nota: 11, texto: "x"}) { nota } }`)
		falla(t, "Ana", `mutation { opinar(entrada: {juego: 4, nota: 0, texto: "x"}) { nota } }`)
		falla(t, "Ana", `mutation { opinar(entrada: {juego: 4, nota: 5, texto: "  "}) { nota } }`)
	})
	t.Run("rechaza un juego que no existe", func(t *testing.T) {
		falla(t, "Ana", `mutation { opinar(entrada: {juego: 99, nota: 5, texto: "x"}) { nota } }`)
		if m, _ := a.Opiniones(t.Context(), []string{"99"}); len(m) > 0 {
			t.Error("guardó la opinión de un juego que no existe")
		}
	})
	t.Run("guarda la opinión a tu nombre", func(t *testing.T) {
		dice(t, pregunta(t, a, "Ana", buena), `{"opinar":{"autor":"Ana","nota":6,"texto":"Para pensar"}}`)
		igual(t, guardadas(), 1)
	})
}

func TestPaso5(t *testing.T) {
	a := juegos.Nuevo()
	s := Servidor(a)
	t.Run("responde a una pregunta normal", func(t *testing.T) {
		dice(t, manda(t, s, "", `{ juegos(primeros: 1) { titulo estudio { nombre } } }`), `{"juegos":[{"titulo":"Nubes","estudio":{"nombre":"Dos Botones"}}]}`)
	})
	t.Run("una demasiado cara no llega a la base", func(t *testing.T) {
		a.Consultas()
		for _, p := range []string{
			`{ juegos(primeros: 50) { id titulo genero salida nota } }`,
			`{ a: juegos(primeros: 40) { id titulo nota } b: juegos(primeros: 40) { id titulo nota } }`,
			`{ juegos(primeros: -1000) { id } juegos2: juegos(primeros: 50) { id titulo salida nota } }`,
		} {
			if r := manda(t, s, "", p); len(r.Errors) == 0 {
				t.Errorf("respondió a %s", p)
			}
		}
		igual(t, len(a.Consultas()), 0)
	})
	t.Run("tus avisos se leen enteros", func(t *testing.T) {
		r := manda(t, s, "", `{ juegos(primeros: 0) { id } }`)
		if len(r.Errors) != 1 || !strings.Contains(r.Errors[0].Message, "50") {
			t.Errorf("dio %v", r.Errors)
		}
	})
	t.Run("los errores internos no salen fuera", func(t *testing.T) {
		rota := juegos.Nuevo()
		rota.Falla = errors.New("clave de la base: 1234")
		r := manda(t, Servidor(rota), "", `{ juegos { id } }`)
		if len(r.Errors) != 1 || strings.Contains(r.Errors[0].Message, "1234") {
			t.Errorf("dio %v", r.Errors)
		}
	})
}
