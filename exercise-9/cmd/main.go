package main

import "fmt"

func main() {

	a := 15
	b := 4

	// desired outputs
	//a + b : 19
	//a - b : 11
	//a * b : 60
	//a / b : 3
	//a % b : 3
	//a > b : true
	//a == b : false
	//a != b : true

	fmt.Println("a + b:", a+b)
	fmt.Println("a - b:", a-b)
	fmt.Println("a * b:", a*b)
	fmt.Println("a / b:", a/b)
	fmt.Println("a %", " b:", a%b)
	fmt.Println("a > b:", a > b)
	fmt.Println("a == b:", a == b)
	fmt.Println("a < b:", a != b)

}
