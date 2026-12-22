package main

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Autor struct {
	ID     uint
	Nombre string
	Libros []Libro
}

type Libro struct {
	ID      uint
	Titulo  string
	AutorID uint
}

func main() {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	db.AutoMigrate(&Autor{}, &Libro{})
	for _, n := range []string{"Julio", "Jorge", "Clarice"} {
		db.Create(&Autor{Nombre: n, Libros: []Libro{{Titulo: "uno"}, {Titulo: "dos"}}})
	}
	consultas := 0
	db.Callback().Query().Before("gorm:query").Register("contar", func(*gorm.DB) { consultas++ })

	var autores []Autor
	db.Find(&autores)
	for i := range autores { // N+1
		db.Where("autor_id = ?", autores[i].ID).Find(&autores[i].Libros)
	}
	fmt.Println("en el bucle:", consultas)

	consultas = 0
	db.Preload("Libros").Find(&autores)
	fmt.Println("con Preload:", consultas, "libros del primero:", len(autores[0].Libros))
}
