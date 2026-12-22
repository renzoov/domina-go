package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
)

type Libro struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo" binding:"required,min=3"`
}

func rutas() *gin.Engine {
	libros := map[string]Libro{"1": {"1", "Rayuela"}}
	r := gin.New()
	r.GET("/libros/:id", func(c *gin.Context) {
		l, ok := libros[c.Param("id")]
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "no existe"})
			return
		}
		c.JSON(http.StatusOK, l)
	})
	r.POST("/libros", func(c *gin.Context) {
		var l Libro
		if err := c.ShouldBindJSON(&l); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "título de 3 letras o más"})
			return
		}
		c.JSON(http.StatusCreated, l)
	})
	return r
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := rutas()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/libros/1", nil))
	fmt.Println(w.Code, w.Body)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/libros", strings.NewReader(`{"titulo":"X"}`)))
	fmt.Println(w.Code, w.Body)
}
