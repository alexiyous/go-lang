package main

import "fmt"

type Contact struct {
	ID    int
	Name  string
	Email string
	Phone string
}

var contactList []Contact
var contactIndexByName map[string]int
var nextID int = 1

func init() {
	contactList = make([]Contact, 0)
	contactIndexByName = make(map[string]int)
}

func addContact(name, email, phone string) {
	if _, exists := contactIndexByName[name]; exists {
		fmt.Printf("Contact already exists: %s\n", name)
		return
	}

	contactList = append(contactList, Contact{
		ID: nextID,
		Name: name,
		Email: email,
		Phone: phone,
	})
	contactIndexByName[name] = nextID - 1
	nextID++
	fmt.Printf("Contact added: %v\n", name)
}

func findContact(name string) *Contact {
	if index, exists := contactIndexByName[name]; exists {
		return &contactList[index]
	}
	return nil
}

func ListContacts() {
	fmt.Println("--- Listing Contacts ---")
	if len(contactList) == 0 {
		fmt.Println("No contacts found.")
		return
	}
	for i, contact := range contactList {
		fmt.Printf("%d. ID: %d, Name: %s, Email: %s, Phone: %s\n", i+1, contact.ID, contact.Name, contact.Email, contact.Phone)
	}

	fmt.Println("")
}

func main() {
	
	addContact("John Doe", "john.doe@example.com", "123-456-7890")
	addContact("Jane Smith", "jane.smith@example.com", "098-765-4321")
	
	editedContact := findContact("John Doe")
	if editedContact != nil {
		editedContact.Email = "john.doe.updated@example.com"
	}

	ListContacts()
}