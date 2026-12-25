package main

import "fmt"


type Employee struct {
	ID   int
	Name string
}

type BusinessPerson struct {
	ID int
	Name string
}

func (e Employee) String() string {
	return e.Name
}

func (e BusinessPerson) String() string {
	return e.Name
}

func main() {

	jane := BusinessPerson{
		ID: 1,
		Name: "Jane",
	}

	fmt.Println(jane)
}