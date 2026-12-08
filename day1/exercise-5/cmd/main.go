package main

import "fmt"

func main() {

	width := 5
	height := 8

	Area := width * height

	Perimeter := (width + height) * 2

	fmt.Printf("Rectangle Calculator: \nArea: %v x %v : %v,\nPerimeter: (%v + %v) x 2 : %v", width, height, Area, width, height, Perimeter,)

}
