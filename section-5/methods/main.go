package main

import (
	"fmt"
	"time"
)

type Employee struct {
	ID        int
	FirstName string
	LastName  string
	Position  string
	Salary    int
	IsActive  bool
	JoinedAt  time.Time
}

func (e Employee) FullName() string {
	return e.FirstName + " " + e.LastName
}

func (e *Employee) Deactivate() {
	e.IsActive = false
}

var id int = 0

func NewEmployee(id *int, firstName, lastName, position string, salary int, isActive bool, joinedAt time.Time) Employee {

	*id++

	return Employee{
		ID: *id,
		FirstName: firstName,
		LastName: lastName,
		Position: position,
		Salary: salary,
		IsActive: isActive,
		JoinedAt: joinedAt,
	}

}

func main() {

	newID := &id
	*newID++

	jane := Employee {
		ID: id,
		FirstName: "Jane",
		LastName: "Doe",
		Position: "Night",
		Salary: 1000,
		IsActive: true,
		JoinedAt: time.Now(),
	}
	fmt.Printf("%+v\n", jane)

	joe := NewEmployee(&id, "John", "Doer", "Thingamabob", 1000, true, time.Now())
	fmt.Printf("%+v\n", joe)


	joePtr := &joe
	joePtr.Salary = 1500
	fmt.Printf("%+v\n", joe)

	jane.Deactivate()
	fmt.Println(jane.IsActive)
	fmt.Println(jane.FullName())
}