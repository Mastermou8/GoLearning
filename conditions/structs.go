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
	fmt.Printf("name before \n%s\n", person.Name)
	modifyPersonName(&person)
	fmt.Printf("name after \n%s\n", person.Name)
	person.UpdateName("John")
	fmt.Printf("name after using method \n%s\n", person.Name)
	//to modify the name of the person
	// we need to pass a pointer to the person struct
	//  to the modifyPersonName function.
	// This is because when we pass a struct to a function, a copy of the struct is made.
	// By passing a pointer, we allow the function to modify the original struct.

	//dereferencing a pointer
	x := 10
	ptr := &x
	fmt.Printf("Value of x: %d\n", x)
	*ptr = 20
	fmt.Printf("Value of x after modification through pointer: %d\n", x)

}

func modifyPersonName(person *Person) {
	person.Name = "Mou"
}

//under is a mehtod reciever, it is a function that is associated with a type.
func (person *Person) UpdateName(newName string) {
	person.Name = newName
}
