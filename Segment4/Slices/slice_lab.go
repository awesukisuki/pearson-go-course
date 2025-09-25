// this is michele's lab
package main

import "fmt"

func main() {
	// create an array
	the_shire := [4]string{"Frodo", "Sam", "Merry", "Pippin"}

	fmt.Println(the_shire)

	// create a slice that only shows the second value
	the_shire := the_shire[1:2]

	fmt.Println(the_shire)

	new_slice := the_shire[0:1]
	fmt.Println(new_slice[0])

	fmt.Println("we are going on an adventure with " + new_slice[0])
}

// Output: we are going on an adventure with Sam
