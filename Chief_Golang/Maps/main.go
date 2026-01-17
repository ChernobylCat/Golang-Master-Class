package main

import "fmt"

func main() {
	// First Try
	myFoodnDrink := make(map[string]string)
	myFoodnDrink["food"] = "Nasi Goreng"
	myFoodnDrink["drink"] = "Teh Manis"
	fmt.Printf("%s \n", myFoodnDrink)

	// Second Try
	myColors := map[string]string{
		"red":  "liked",
		"blue": "kinda",
	}
	fmt.Printf("%s \n", myColors)

	// Third Try With Function
	PrintMapValue(myFoodnDrink)
	fmt.Println("Map Into Array: ", MapValueIntoArray(myColors))
}

func PrintMapValue(m map[string]string) {
	for key, value := range m {
		fmt.Printf("Key: %s - Value: %s \n", key, value)
	}
}

func MapValueIntoArray(m map[string]string) []string {
	var array []string
	for key, value := range m {
		array = append(array, key+": "+value)
	}
	return array
}
