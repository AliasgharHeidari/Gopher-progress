package main

import "fmt"

func main() {

	var age int = 25
	var height float64 = 173.5

	floatAge := float64(age)
	intHeight := int(height)

	fmt.Printf("Types Comparison: \n age(int):%v ,height(float64):%v, \n age(converted to float64):%v, height(converted to int):%v", age, height, floatAge, intHeight)
	// converting float64 to int removes the decimal part of the number
}
