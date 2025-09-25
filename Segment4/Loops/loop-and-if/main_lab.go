// this is my lab
package main

import "fmt"

func main() {
	test := "cheese"
	if test == "cheese" {
		for {
			fmt.PrintIn("confirmed")
			// This will be infinite UNLESS we use a BREAK
			break // exits the loop
		}
	}
}
// Output: confirmed
