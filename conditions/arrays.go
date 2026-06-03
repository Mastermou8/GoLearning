package conditions

import "fmt"

func RunArr() {
	//array//array
	numbers := [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array:", numbers)
	//use array for fix list that save memory
	//a slice is a reference to an array,
	// it can grow and shrink in size,
	// and it has a length and a capacity.
	//slice
	slice := numbers[1:4]
	fmt.Println("Slice:", slice)

	//append to slice
	slice = append(slice, 6)
	fmt.Println("Slice after append:", slice)

	//length and capacity of slice
	fmt.Println("Length of slice:", len(slice))
	fmt.Println("Capacity of slice:", cap(slice))
	//the capacity of a slice is the number of elements in the underlying array,
	// starting from the first element of the slice.
	// When you append to a slice and it exceeds its capacity,
	// Go automatically allocates a new array with a larger capacity,
	// copies the existing elements to the new array, and updates the slice to reference the new array.
	//and the old array will be garbage collected if there are no more references to it.
	for i, v := range slice {
		fmt.Printf("Index: %d, Value: %d\n", i, v)
	}
	//here i is the index of the element in the slice, a
	// nd v is the value of the element at that index.
	example := map[string]string{
		"this is a key": "this is a value",
	}
	fmt.Println("Map:", example)
	fmt.Println("printing key only:", example["this is a key"])
	//this is how you add to a map
	example["another key"] = "another value"
	fmt.Println("Map after adding another key:", example)
	delete(example, "this is a key")
	fmt.Println("Map after deleting a key:", example)
}
