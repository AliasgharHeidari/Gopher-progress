package main

import "fmt"

func main() {
	var baseSalary float64 = 3000
	var bonusPercentage float64 = 20
	var taxPercentage float64 = 10

	// bonus formula (base x bonus percentage) ÷ 100

	bonus := (baseSalary * bonusPercentage) / 100
	gross := baseSalary + bonus
	tax := (gross * taxPercentage) / 100

	finalSalary := gross - tax

	fmt.Println("Employee Salary Calculator")
	fmt.Println("base salary:", baseSalary)
	fmt.Println("bonus percentage:", bonusPercentage)
	fmt.Println("tax percentage:", taxPercentage)
	fmt.Println("bonus:", bonus)
	fmt.Println("gross:", gross)
	fmt.Println("tax:", tax)
	fmt.Println("final salary:", finalSalary)

}
