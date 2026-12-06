package main

import (
	"errors"
	"fmt"
	"strings"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("Divided by zero")
	}

	return a / b, nil
}

func splitName(fullName string) (firstName, lastName string) {
	parts := strings.Split(fullName, " ")

	firstName = parts[0]
	lastName = parts[len(parts) - 1]

	return firstName, lastName
}

func main() {
	value, err := divide(10, 0)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(value)
	}

	firstName, lastName := splitName("Alex Abraham Jack")

	fmt.Println(firstName, lastName)
}
