package main

import (
	"fmt"
	"io"
	"net/http/httptest"

	"github.com/gofiber/fiber/v3"
)

type Libro struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
}

func main() {
	libros := map[string]Libro{"1": {"1", "Rayuela"}}
	app := fiber.New()
	app.Get("/libros/:id", func(c fiber.Ctx) error {
		l, ok := libros[c.Params("id")]
		if !ok {
			return fiber.NewError(fiber.StatusNotFound, "no existe")
		}
		return c.JSON(l)
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/libros/1", nil))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(b))
}
