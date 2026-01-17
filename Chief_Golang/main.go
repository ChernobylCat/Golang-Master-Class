package main

import (
	"Chief_GoLand/TourDeGo"
	"fmt"
	uuid2 "github.com/google/uuid"
	"math"
	"math/rand"
	"rsc.io/quote/v4"
	_ "time"
)

func basicFundamental() {
	// Testing New Package
	fmt.Println("Test Goland")
	fmt.Println("This is Quote GO: ", quote.Go())
	fmt.Println("This is Quote Hello: ", quote.Hello())
	fmt.Println("This is Quote Glass: ", quote.Glass())
	fmt.Println("This is Quote Opt: ", quote.Opt())

	// -----------------------------------------------------------

	//	Declares Some Variables
	//var str string
	//var n, m int
	var (
		name  string
		email string
		age   int
	)

	// -----------------------------------------------------------

	//	Assigning Variables
	//var city string = "Jakarta"
	//var myNum int = 100

	// -----------------------------------------------------------

	//	Declare Using Defining Data Type
	//country := "Deutch"
	//myVal := 10

	name = "Miranda"
	email = "Ty@gmail.com"
	age = 20

	fmt.Println(name, email, age)

	// -----------------------------------------------------------

	//	Arithmetic Operation
	var mathA int = 5
	var mathB int = 5
	math1 := mathA + mathB
	//math1 := math_a - math_b
	//math1 := math_a / math_b
	//math1 := math_a * math_b
	fmt.Printf("%d + %d = %d\n", mathA, mathB, math1)

	// -----------------------------------------------------------

	//	Increment, Decrement
	//	mathA--
	//	mathB++

	// -----------------------------------------------------------

	//	Getting Input From Keyboard
	fmt.Println("Circle Area Calculation: ")
	fmt.Print("Enter a Radius Value: ")
	var radius float64 = 6
	//_, _ = fmt.Scanf("%f", &radius)
	area := math.Pi * math.Pow(radius, 2)
	fmt.Printf("Circle Area With Radius %.2f = %.2f \n\n", radius, area)

	// -----------------------------------------------------------

	//	Comparison Operator
	/*
		== is equal to
		!= is not equal
		> is greater than
		< is less than
		>= is greater than or equal to
		<= is less than or equal to
	*/
	fmt.Println("Comparison Operator: ", mathA == mathB)

	// -----------------------------------------------------------

	//	Logical Operator
	// && and
	// || or
	//	! not
	//	fmt.Println(a>b && a!=b)
	//	fmt.Println(!(a>=b))
	//	fmt.Println(a==b || a>b)

	// -----------------------------------------------------------

	//	Decision
	//	If Else
	var isCoffeeMachineReady bool = true
	if isCoffeeMachineReady {
		fmt.Println("The Coffee Machine is Ready to Serve Customers!")
	} else {
		fmt.Println("The Coffee Machine is Broken!")
	}

	// -----------------------------------------------------------

	//	Switch Case
	selected := 2
	switch selected {
	case 1:
		fmt.Println("Currently You're at Level 1")
	case 2:
		fmt.Println("Currently You're at Level 2")
	default:
		fmt.Println("We Do Not Know.., Sorry!")
	}

	// -----------------------------------------------------------

	//	Iteration - For
	var myI int = 0
	var myJ int = 0
	for myI = 0; myI <= 3; myI++ {
		fmt.Println("For")
		for myJ = 0; myJ < 3; myJ++ {
			fmt.Print("-")
		}
	}

	// -----------------------------------------------------------

	//	Iteration - While
	//	Go Doesn't Provide "while" Syntax. We Can Use "for"
	myWhile := 0
	for myWhile <= 2 {
		fmt.Println("Trying While Alike")
		myWhile++
	}

	// -----------------------------------------------------------

	//	Break And Continue
	for myBricon := 2; myBricon <= 4; myBricon++ {
		if myBricon == 3 {
			break
		}
		fmt.Println("Bricon Stop at: ", myBricon)
	}

	for myGear := 7; myGear >= 5; myGear-- {
		if myGear == 6 {
			fmt.Println("Gear Continued to: ", myGear)
			continue
		}
		fmt.Println("Gear Stop at: ", myGear)
	}

	// -----------------------------------------------------------

	//	Array And Array 2D
	var myNumbers [5]int
	var cities [5]string
	var matrix [3][3]int // Array 2D

	//	Insert Cities Data
	fmt.Println("Inserting Data to Array")
	for myK := 0; myK < 5; myK++ {
		myNumbers[myK] = myK
		cities[myK] = fmt.Sprintf("City %d", myK)
	}

	//	Insert Matrix Data
	for myL := 0; myL < 3; myL++ {
		for myM := 0; myM < 3; myM++ {
			matrix[myL][myM] = rand.Intn(100)
		}
	}

	// Displaying Cities Data
	fmt.Println("Display Cities Array Data: ")
	for myN := 0; myN < 5; myN++ {
		fmt.Println(myNumbers[myN], ". ", cities[myN])
	}

	//	Display Matrix Data
	fmt.Println("Displaying Matrix Data: ")
	for myO := 0; myO < 3; myO++ {
		for myP := 0; myP < 3; myP++ {
			fmt.Println(matrix[myO][myP])
		}
	}

	// -----------------------------------------------------------

	//	Map
	products := make(map[string]int)
	customers := make(map[string]string)

	//	Insert Data
	fmt.Println("Inserting Map Data: ")
	products["product1"] = rand.Intn(100)
	products["product2"] = rand.Intn(100)
	products["product3"] = rand.Intn(100)

	uuid := uuid2.New()
	customers["uniq1"] = uuid.String()
	customers["uniq2"] = uuid.String()
	customers["uniq3"] = uuid.String()

	//	Displaying Map Data
	fmt.Println(products["product1"], products["product2"], products["product3"])
	fmt.Println(customers["uniq1"], customers["uniq2"], customers["uniq3"])
}

//	Functions
//
// Simple Function
func greeting() {
	fmt.Println("Hello World")
}

// Function With Parameter
func circleArea(r float64) {
	area := math.Pi * math.Pow(r, 2)
	fmt.Printf("Circle Area (r=%.2f) = %.2f \n", r, area)
}
func multiply3var(a int, b int, c int) {
	result := a * b * c
	fmt.Printf("a=%.2f, b=%.2f, c=%.2f, = %.2f", a, b, c, result)
}

// Function With Returning Value
func advanceCalculate(a, b, c float64) float64 {
	result := a * b * c
	return result
}

// Function With Multiple Returning Values
func compute(a, b, c float64, name string) (float64, float64, string) {
	result1 := a * b * c
	result2 := a + b + c
	result3 := result1 / result2
	newName := fmt.Sprintf("%s value = %.2f", name, result3)

	return result1, result2, newName
}

// Function With Multiple Parameter And Returning Value
func add(numbers ...int) int {
	result := 0
	for _, number := range numbers {
		result += number
	}
	return result
}

// Closure Function
func closureFunction(name string) {
	hoo := func(a, b int) {
		result := a * b
		fmt.Printf("hoo() =  %d \n", result)
	}
	//joo := func(a, b int) int {
	//	return a * b / a
	//}

	fmt.Printf("closureFunction(%s) was Called\n", name)
	rte hoo(5, 5)
	//val := joo(8, 8)
	//fmt.Printf("val From joo() = %d \n\n", val)
}

// Recursion Function
func fibonacci(n int) int {
	if n == 0 {
		return 0
	} else if n == 1 {
		return 1
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

func main() {
	greeting()
	basicFundamental()
	circleArea(99)
	multiply3var(6, 7, 12)

	advanceVal := advanceCalculate(9, 54, 99)
	fmt.Println("Advance Calculate Func: ", advanceVal)

	valCompute1, valCompute2, valCompute3 := compute(128, 256, 512, "Dodge Charge Formula")
	fmt.Println("The Computed Function: ", valCompute1, valCompute2, valCompute3)

	resultAdd := add(1, 2, 3, 9, 7, 8, 6, 4, 3, 34, 513, 25, 346)
	fmt.Printf("add func = %d \n", resultAdd)

	closureFunction("I'm Closure Function")

	retFib := fibonacci(1550)
	fmt.Printf("The Fibonacci: %d \n", retFib)

	//	Pointers
	//	to Know The Memory Address, Add '&' in Front of Value of Variable
	var myTestPointer int = 10
	fmt.Println("Print Normal Value: ", myTestPointer)
	fmt.Println("Print With Memory Address", &myTestPointer)

	//var myPointer *int
	//var myNumPointer *int
	//myValInt := new(int)
	//myNumPointer = new(int)
	//*myNumPointer = myTestPointer // Set Value
	//myNumPointer = &myTestPointer // Add Address
	//fmt.Println("=== Pointer Num ===")
	//fmt.Println(*myNumPointer) // Print Value
	//fmt.Println(myNumPointer)  // Print Address
	//fmt.Println("=== Pointer Val ===")
	//fmt.Println(*myValInt) // Print Address
	//fmt.Println(myValInt)  // Print Value

	// TourDeGo
	fmt.Println(TourDeGo.TourDeFrance())
	fmt.Println(TourDeGo.TourDeRome())
}
