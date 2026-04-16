package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode int
}

type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

func main() {
	p1 := person{
		firstName: "Alice",
		lastName:  "Smith",
		contact: contactInfo{
			email:   "alice@example.com",
			zipCode: 12345,
		},
	}
	p2 := person{
		firstName: "Bob",
		lastName:  "Johnson",
		contact: contactInfo{
			email:   "bob@example.com",
			zipCode: 67890,
		},
	}

	// fmt.Printf("%+v\n", p1)
	// fmt.Printf("%+v\n", p2)

	p1.updateName("Alicia")
	fmt.Printf("%+v\n", p1)

	p1.updateNamePointer("Alicia")
	fmt.Printf("%+v\n", p1)

	//Turn value into a pointer => &value
	// p2Pointer := &p2
	// p2Pointer.updateNamePointer("Bobby")
	// fmt.Printf("%+v\n", p2)

	//Shortcut
	p2.updateNamePointer("Bobby")
	fmt.Printf("%+v\n", p2)
}

func (p person) updateName(newFirstName string) {
	p.firstName = newFirstName
}

func (p *person) updateNamePointer(newFirstName string) {
	//Turn pointer into a value => *pointer
	(*p).firstName = newFirstName
}
