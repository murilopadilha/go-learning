package main

import (
	"net/http"

	"github.com/murilopadilha/go-learning/controllers"
)

func main() {
	controllers.RegisterControllers()
	http.ListenAndServe(":3000", nil)
}
