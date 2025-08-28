// calculator/Calculaotr.go
package calculator

import "fmt"

//Calculator prompts the user for two numbers and prints theirs sum.
//Note: The function name starts with a captial letter to make it "exported" and accessible from other packages
func Calculator() {
	var num1, num2 int
	fmt.Println("------------Simple Adder -----")
	fmt.Println("Enter the first number: ")
	fmt.Scanln(&num1)
	fmt.Println("Enter the second number: ")
	fmt.Scanln(&num2)

	result := num1 + num2
	fmt.Printf("Result: %d + %d = %d\n", num1, num2, result)

}
