package main

import "fmt"

func main() {

	inputSeconds := 40000
	inputBackUp := inputSeconds
	minutes := 0
	hours := 0
	for inputSeconds >= 60 {
		inputSeconds = inputSeconds - 60
		minutes++
	}
	for minutes >= 60 {
		minutes = minutes - 60
		hours++
	}

	fmt.Println("input seconds:", inputBackUp)
	fmt.Println("hours:", hours)
	fmt.Println("minutes:", minutes)
	fmt.Println("seconds:", inputSeconds)
}
