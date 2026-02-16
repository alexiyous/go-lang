package main

import "fmt"

func main() {
	studentGrades := map[string]int{
		"Alice": 90,
		"James": 85,
		"Dan":   60,
	}

	fmt.Printf("%+v\n", studentGrades)
	studentGrades["Alice"] = 95
	fmt.Printf("%+v\n", studentGrades)

	alice, ok := studentGrades["Alice"]
	if ok {
		fmt.Printf("%+v\n", alice)
	}

	if _, ok := studentGrades["Dan"]; ok {
		fmt.Printf("Bob: %+v\n", studentGrades)
	}

	delete(studentGrades, "Dan")
	fmt.Print(studentGrades, "\n")

	var zeroMap map[string]int

	if zeroMap == nil {
		fmt.Print(zeroMap)
	}
}