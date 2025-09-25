package main // my lab solution

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5}
	for i, num := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", i, num)
	}

	// numbers := []int{10, 12}
	// for a, b := range numbers {
	// 	fmt.Println(a, b)
	// }
}
