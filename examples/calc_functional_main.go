package main

import "fmt"

func calculate(a, b float64, op string) float64 {
	if operation, exists := operations[op]; exists {
		return operation(a, b)
	}
	return 0 // invalid operation
}

func main() {
	fmt.Println("3 + 5 =", calculate(3, 5, "+"))
	fmt.Println("10 - 2 =", calculate(10, 2, "-"))
	fmt.Println("6 * 7 =", calculate(6, 7, "*"))
	fmt.Println("8 / 4 =", calculate(8, 4, "/"))
}
