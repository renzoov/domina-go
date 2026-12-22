package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/labstack/echo/v5"
)

type Libro struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
}

func main() {
	libros := map[string]Libro{"1": {"1", "Rayuela"}}
	e := echo.New()
	e.GET("/libros/:id", func(c *echo.Context) error {
		l, ok := libros[c.Param("id")]
		if !ok {
			return echo.NewHTTPError(http.StatusNotFound, "no existe")
		}
		return c.JSON(http.StatusOK, l)
	})

	for _, ruta := range []string{"/libros/1", "/libros/9"} {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
	}
}
