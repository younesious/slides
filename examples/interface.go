package main

import (
	"fmt"
	myInterface "mypresent/utils"
)

func main() {
	srw := &myInterface.StringRW{}  // Create instance
	srw.Write([]byte("Hello, Go!")) // Write to it

	buffer := make([]byte, 10) // Create buffer
	srw.Read(buffer)           // Read into buffer

	fmt.Println("Content:", string(buffer)) // Display content
}
