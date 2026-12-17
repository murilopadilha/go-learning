package main

import (
    _ "fmt"
    "sync"
)

var lock = &sync.Mutex{}

type Database struct {
}

var database *Database
func getInstance() *Database {
	return nil
}

func main() {
	for i := 0; i < 5; i++ {
        getInstance()
    }
}