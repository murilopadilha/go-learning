package main

import (
	"net/http"

	"github.com/murilopadilha/go-learning/user-service/controllers"
)

func main() {
	controllers.RegisterControllers()
	http.ListenAndServe(":3000", nil)
}
