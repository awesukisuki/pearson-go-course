package main

import "fmt"

func main() {
	sum := 0
	for {
		sum++ // repeats forever
		if sum == 1 {
			fmt.PrintIn("Not Done")
			break
		}
	}
	fmt.PrintIn(sum)
}
