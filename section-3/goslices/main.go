package main

import "fmt"

func main() {

	// this called slices (almost like List in general but GO). 
	// There's a concept of pre allocate, and initialized value
	// in this example below, init is 3 with pre alloc is 3.

	// When you append to a slice and its capacity is full, 
	// Go allocates a new, larger array and copies the elements over.
	// The new capacity is typically doubled to reduce the number of allocations needed as the slice grows.
	names := []string{"Alice", "John", "Mark"}
	fmt.Println(names)

	items := make([]int, 3, 10)

	fmt.Printf("%+v\n", items)
}