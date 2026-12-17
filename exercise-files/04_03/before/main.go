package main

import (
    "fmt"
)

// Iterator Interface
type Iterator interface {
    hasNext() bool
    next() interface{}
}

// Collection Interface
type Collection interface {
    getIterator() Iterator
}

type IceCreamFlavor struct {
    name string
}


// Concrete Iterator 
type IceCreamIterator struct {
    flavors []IceCreamFlavor
    current int
}

func (i *IceCreamIterator) hasNext() bool {
	return false
}

func (i *IceCreamIterator) next() interface{} {
	return nil
}

// Concrete Collection
type IceCreamShop struct {
    flavors []IceCreamFlavor
}

func (s *IceCreamShop) getIterator() Iterator {
	return nil
}

func main () {
	shop := &IceCreamShop{
		flavors: []IceCreamFlavor{
			{"Chocolate"},
			{"Vanilla"},
			{"Pistachio"},
			{"Cookies & Cream"},
		},
	}

	iterator := shop.getIterator()
	for iterator.hasNext() {
		flavor := iterator.next().(IceCreamFlavor)
		fmt.Printf("%s\n", flavor.name)
	}
}