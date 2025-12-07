package main

import "fmt"

func main() {
	a, b, op := getInput()
	var result float64
	switch op {
	case "+":
		result = sum(a, b)
	case "-":
		result = sub(a, b)
	case "*":
		result = mul(a, b)
	case "/":
		result = div(a, b)
	default:
		fmt.Println("Error")
		return
	}
	fmt.Printf("Result: %.2f\n", result)

}
func sum(a, b float64) float64 {
	return a + b
}
func sub(a, b float64) float64 {
	return a - b
}
func mul(a, b float64) float64 {
	return a * b
}
func div(a, b float64) float64 {
	if b == 0 {
		fmt.Println("Error")
		return 0
	}
	return a / b
}
func getInput() (float64, float64, string) {
	var a, b float64
	var op string
	fmt.Print("First number:")
	fmt.Scanln(&a)
	fmt.Print("Second number:")
	fmt.Scanln(&b)
	fmt.Print("Operator (+, -, /, *):")
	fmt.Scanln(&op)
	return a, b, op
}
