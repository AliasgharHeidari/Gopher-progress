package main

import "fmt"

func main() {
	productName := "headphone"
	unitPrice := 200
	quantity := 5
	discountPercentage := 10

	subTotal := unitPrice * quantity
	discount := (subTotal * discountPercentage) / 100

	finalPrice := subTotal - discount

	fmt.Println("product name:", productName)
	fmt.Println("quantity:", quantity)
	fmt.Println("discount percentage:", discountPercentage)
	fmt.Println("discount:", discount)
	fmt.Println("final price:", finalPrice)
}
