package conditions

import "fmt"

type Person struct {
	Name string
	Age  int
}

func RunStructs() {
	person := Person{Name: "John", Age: 25}
	fmt.Printf("This is our Person: %v\n", person)

	employee := struct {
		name string
		id   int
	}{
		name: "Alice",
		id:   12345,
	}
	fmt.Printf("This is our Employee: %v\n", employee)

	type Address struct {
		Street string
		City   string
		Zip    string
	}
	type Contact struct {
		Email   string
		Phone   string
		Address Address
	}

	contact := Contact{
		Email: "alice@example.com",
		Phone: "123-456-7890",
		Address: Address{
			Street: "123 Main St",
			City:   "Anytown",
			Zip:    "12345",
		},
	}
	fmt.Printf("This is our Contact: %v\n", contact)
}
