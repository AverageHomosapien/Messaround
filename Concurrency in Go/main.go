package main

import (
	"code/testing/concurrency-in-go/concurrency"
	"fmt"
)

// Throw a ref to your latest creation and then add some tests to check the behavior!
func main() {
	fmt.Println("I am main and I am running")

	names := []string{"Jesseye", "Mark", "Alice", "Patrick"}

	results := concurrency.ReverseStrings(names, 3)

	for _, s := range results {
		fmt.Println(s)
	}

	fmt.Println("I have exited")
}
