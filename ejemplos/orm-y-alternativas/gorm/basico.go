package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Producto struct {
	ID     uint
	Nombre string `gorm:"not null"`
	Precio int
}

func main() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		fmt.Println(err)
		return
	}
	db.AutoMigrate(&Producto{}) // crea la tabla «productos»
	ctx := context.Background()
	productos := gorm.G[Producto](db)

	p := Producto{Nombre: "té", Precio: 250}
	fmt.Println(productos.Create(ctx, &p), "id", p.ID) // crear

	baratos, err := productos.Where("precio <= ?", 300).Order("precio").Find(ctx) // buscar
	fmt.Println(baratos, err)

	n, err := productos.Where("id = ?", p.ID).Update(ctx, "precio", 280) // editar
	fmt.Println(n, err)

	n, err = productos.Where("id = ?", p.ID).Delete(ctx) // borrar
	fmt.Println(n, err)

	_, err = productos.Where("id = ?", p.ID).First(ctx)
	fmt.Println(errors.Is(err, gorm.ErrRecordNotFound))
}
