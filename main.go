package main

import (
	"fmt"

	"github.com/murilopadilha/go-learning/models"
)

func main() {
	u := models.User{
		ID:        2,
		FirstName: "Murilo",
		LastName:  "Miorim",
	}

	fmt.Println(u)
}
