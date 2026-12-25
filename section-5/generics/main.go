package main

import "fmt"

type Number interface {
	int | float64 | float32 | string
}

func Sum[T Number](numbers ...T) T {
	var total T
	for _, n := range numbers {
		total += n
	}

	return total
}

func main() {

	fmt.Println(Sum(30.2, 1.5))
	fmt.Println(Sum(1,2,3))
	fmt.Println("Jane", "Doe", "Hel")
}