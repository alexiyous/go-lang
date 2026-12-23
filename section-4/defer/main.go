package main

import "fmt"

func simpleDefer() {
	fmt.Println("Start")
	defer fmt.Println("deferred called")
	fmt.Println("End")
}

func lifoSimpleDefer() {
	fmt.Println("Start")
	defer fmt.Println("First: deferred")
	defer fmt.Println("Second: deferred")
	fmt.Println("End")
}

func main() {
    defer func() {
		fmt.Println("Deferred function in Main")
	}()

	lifoSimpleDefer()

	fmt.Println("End of Main")
}
