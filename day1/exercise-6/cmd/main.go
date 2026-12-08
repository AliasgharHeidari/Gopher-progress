package main

import "fmt"

func main() {

	a := 10
	b := 20
	fmt.Printf("before swap: a:%v b:%v", a, b)
	fmt.Println()
	//temp variable
	c := a

	//swap
	a = b
	b = c

	fmt.Printf("after swap: a:%v b:%v", a, b)

}
