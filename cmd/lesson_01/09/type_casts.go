package main

import (
	"fmt"
	"reflect"
)

func main() {
	// var length float64 = 1.2
	// var width int = 2
	// // errors:
	// fmt.Println("Area is", length*width)
	// fmt.Println("length > width?", length > width)

	var myInt int = 2
	fmt.Println(reflect.TypeOf(myInt))
	fmt.Println(reflect.TypeOf(float64(myInt)))

	var length float64 = 1.2
	var width int = 2
	fmt.Println("Area is", length*float64(width))
	fmt.Println("length > width?", length > float64(width))

	// cast int(length2) loosing 0.75 !
	var length2 float64 = 3.75
	var width2 int = 5
	width = int(length2)
	fmt.Println(width2)

	// exercise:
	var price int = 100
	fmt.Println("Price is", price, "dollars.")
	var taxRate float64 = 0.08
	var tax float64 = float64(price) * taxRate
	fmt.Println("Tax is", tax, "dollars.")
	var total float64 = float64(price) + tax
	fmt.Println("Total cost is", total, "dollars.")
	var availableFunds int = 120
	fmt.Println(availableFunds, "dollars available.")
	fmt.Println("Within budget?", total <= float64(availableFunds))
}
