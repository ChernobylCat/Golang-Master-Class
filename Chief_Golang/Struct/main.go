package main

import "fmt"

type Person struct {
	firstName string
	lastName  string
	ContactInfo
}

type ContactInfo struct {
	email   string
	address string
}

func main() {
	// var mae person
	// mae.firstName = "Maeeeee"
	// mae.lastName = "Borrowski"

	// maePointer := &mae                     // Without Shortcut
	// maePointer.updateFirstName("Mae Here") // Without Shortcut
	// maePointer.print()                     // Without Shortcut

	jim := Person{
		firstName: "Jimmy",
		lastName:  "Anderson",
		ContactInfo: ContactInfo{
			email:   "Jim@gmail.com",
			address: "Singapore",
		},
	}

	jim.Print()
	jim.updateFirstName("Jimmm") // With Shortcut
	jim.Print()
}

func (p *Person) updateFirstName(newFirstName string) {
	(*p).firstName = newFirstName
}

func (p Person) Print() {
	fmt.Printf("%+v \n", p)
}
