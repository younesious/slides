package main

import "fmt"

func calculate(a, b float64, operation string) float64 {
	switch operation {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		if b != 0 {
			return a / b
		}
		return 0
	default:
		return 0
	}
}
func main() {
	fmt.Println(calculate(10, 5, "+")) // 15
	fmt.Println(calculate(10, 5, "/")) // 2
}
