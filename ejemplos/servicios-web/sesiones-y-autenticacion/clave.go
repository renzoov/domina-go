package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	hash, err := bcrypt.GenerateFromPassword([]byte("mi clave larga"), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(bcrypt.CompareHashAndPassword(hash, []byte("mi clave larga")) == nil)
	fmt.Println(bcrypt.CompareHashAndPassword(hash, []byte("otra")) == nil)
}
