package main

import (
	"fmt"
	"reflect"
)

func main() {

	// declaration
	var quantity int
	var length, width float64
	var customerName string

	// initialization
	quantity = 4
	length, width = 1.2, 2.4
	customerName = "Damon Cole"

	fmt.Println("has ordered", quantity, "sheets")
	fmt.Println("each with an area of", length*width, "square meters")
	fmt.Println(customerName)
	fmt.Println()

	// declaration + initialization
	var quantity2 int = 4
	var length2, width2 float64 = 1.2, 2.4
	var customerName2 string = "Damon Cole"
	fmt.Println(quantity2)
	fmt.Println(length2*width2, "square meters")
	fmt.Println(customerName2)
	fmt.Println()

	// declaration + initialization, no need mentioned type
	var quantity3 = 4
	var length3, width3 = 1.2, 2.4
	var customerName3 = "Damon Cole"
	fmt.Println(reflect.TypeOf(quantity3))
	fmt.Println(reflect.TypeOf(length3))
	fmt.Println(reflect.TypeOf(width3))
	fmt.Println(reflect.TypeOf(customerName3))
	fmt.Println()

	// short declaration
	quantity4 := 4
	length4, width4 := 1.2, 2.4
	customerName4 := "Damon Cole"
	fmt.Println(reflect.TypeOf(quantity4))
	fmt.Println(reflect.TypeOf(length4))
	fmt.Println(reflect.TypeOf(width4))
	fmt.Println(reflect.TypeOf(customerName4))
}
