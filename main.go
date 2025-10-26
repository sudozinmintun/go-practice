package main

import "fmt"

func main() {
	name := "Go"
	fmt.Printf("Address of name (with 0x prefix): %p\n", &name)     //%p: Prints the pointer value in hexadecimal with a 0x prefix.
	fmt.Printf("Address of name (without 0x prefix): %#p\n", &name) //%#p: Prints the pointer value in hexadecimal without the 0x prefix.

	value := 100
	ptr := &value                               // ptr holds the address of 'value'
	fmt.Println("Value through pointer:", *ptr) // Dereference ptr to get the value
	*ptr = 200                                  // Change the value at the address
	fmt.Println("New value of 'value':", value)
	fmt.Printf("Address of value: %p\n", &value)
	fmt.Printf("Address of ptr: %p\n", &value)
}
