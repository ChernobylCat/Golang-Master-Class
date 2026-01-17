package main

import (
	"fmt"
	"time"
)

type Employee struct {
	id      int
	name    string
	country string
	created time.Time
}

func main() {
	var emp Employee
	newEmp := new(Employee)

	//	Set Value
	emp.id = 2
	emp.country = "Singapore"
	emp.name = "Henry"
	emp.created = time.Now()

	//	Display
	fmt.Println("= = = = = =")
	fmt.Println(emp.id)
	fmt.Println(emp.name)
	fmt.Println(emp.country)
	fmt.Println(emp.created)

	fmt.Println("= = = = = =")
	fmt.Println(newEmp.id)
	fmt.Println(newEmp.name)
	fmt.Println(newEmp.country)
	fmt.Println(newEmp.created)
}
