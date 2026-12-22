package main

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Producto struct {
	ID     uint
	Nombre string
	Precio int
}

func main() {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	fmt.Println(db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Where("precio <= ?", 300).Order("precio").Find(&[]Producto{})
	}))
}
