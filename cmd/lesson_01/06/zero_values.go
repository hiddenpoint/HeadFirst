package main

import (
	"fmt"
	"reflect"
)

func main() {

	var myInt int
	fmt.Println(reflect.TypeOf(myInt).String() + ":")
	fmt.Println(myInt)
	fmt.Println()

	var myFloat float64
	fmt.Println(reflect.TypeOf(myFloat).String() + ":")
	fmt.Println(myFloat)
	fmt.Println()

	var myString string
	fmt.Println(reflect.TypeOf(myString).String() + ":")
	fmt.Println(myString)
	fmt.Println()

	var myBool bool
	fmt.Println(reflect.TypeOf(myBool).String() + ":")
	fmt.Println(myBool)
	fmt.Println()
}
