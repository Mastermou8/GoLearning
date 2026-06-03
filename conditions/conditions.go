package conditions

import "fmt"


func Run() {
	fmt.Println("Running conditions...")
	fmt.Println("Enter a number:")

	var a int
	fmt.Scanln(&a)

	if a > 5 {
		fmt.Println("a is greater than 5")
	} else {
		fmt.Println("a is less than or equal to 5")
	}

	switch {
	case a == 5:
		fmt.Println("a is equal to 5")
	default:
		fmt.Println("a is not equal to 5")
	}
}
