package main

import (
	"context"
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Producto struct {
	ID     uint
	Nombre string
	Precio int
}

func main() {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	db.AutoMigrate(&Producto{})
	ctx := context.Background()
	gorm.G[Producto](db).CreateInBatches(ctx, &[]Producto{{Nombre: "té"}, {Nombre: "sal"}}, 10)
	n, _ := gorm.G[Producto](db).Where("1 = 1").Update(ctx, "precio", 500)
	fmt.Println(n)
}
