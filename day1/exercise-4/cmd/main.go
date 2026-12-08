package main

import "fmt"

func main() {

	var C float64 = 30

	// temperature conversion formula
	F := (C * 1.8) + 32

	fmt.Printf("Temperature Conversion: \n Input %v degrees Celsius, converted to %v degrees Fahrenheit", C, F)

}
