package main

import "fmt"

func main() {
	var numbers [2]int
	fmt.Printf("%+v\n", numbers)

	numbersClone := numbers
	numbersClone[0] = 1
	fmt.Print(numbersClone, "\n")

	primes := [4]int{2, 3, 5, 7}
	fmt.Println(primes)

	for i := 0; i < len(primes); i++ {
		fmt.Printf("%+v\n", primes)
	}

	var matrix [2][3]int
	matrix[0][0] = 3
	fmt.Printf("%+v\n", matrix)
}