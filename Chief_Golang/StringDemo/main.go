package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {

	// Concatenating Strings
	str1 := "Hello"
	str2 := "World"
	str3 := "!"
	var myConcatenatedStr = str1 + str2 + str3
	fmt.Println(myConcatenatedStr)

	str4 := fmt.Sprintf("%s %s", str1, str2)
	fmt.Println(str4)

	//	String to Numeric
	strToN1 := "5"
	strToN2 := "12.91238"
	var err error
	var intVal int64
	intVal, err = strconv.ParseInt(strToN1, 10, 32)
	if err == nil {
		fmt.Println("From String to Integer: ", intVal)
	} else {
		fmt.Println(err)
	}

	var floatVal2 float64
	floatVal2, err = strconv.ParseFloat(strToN2, 64)
	if err == nil {
		fmt.Println("From String to Float: ", floatVal2)
	} else {
		fmt.Println(err)
	}

	//	Numeric to String
	fmt.Println("Numeric to String")
	myNum1 := 4
	myNum2 := 7.1322222
	var strToNum1 string
	var strToNum2 string
	strToNum1 = fmt.Sprintf("%d", myNum1)
	strToNum2 = fmt.Sprintf("%f", myNum2)
	fmt.Println("From Int to String: ", strToNum1)
	fmt.Println("From Float to String: ", strToNum2)

	//	String Parser
	fmt.Println("=== Demo String Parser ===")
	data := "Berlin;Amsterdam;London;Tokyo"
	fmt.Println("Raw Data: ", data)
	cities := strings.Split(data, ";")
	for _, city := range cities {
		fmt.Println("Parsed Data: ", city)
	}

	//	Check String Length
	myTestLength := "Hello World"
	fmt.Println("The Length of This String is: ", len(myTestLength))

}
