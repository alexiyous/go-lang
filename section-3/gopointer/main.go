package main

import "fmt"

// in this function, we try to modified a value that are passed through the parameter
// but this will only modify the parameter value itself, not thw original variable that is passed through the param
func modifyValue(val int) {
	val *= 10
	fmt.Printf("modifyValue: %+v\n", val)
}

func modifyPointer(val *int) {
	*val *= 10
	fmt.Printf("modifyPointer: %+v\n", *val)
}

func main() {

	number := 10
	var val *int = &number

	println(val, *val)

	modifyValue(number)
	println(number)

	modifyPointer(&number)
	println(number)

}