package main

import "fmt"

func main() {
	result := monkeyCount(1)
	fmt.Println(result)
}

func monkeyCount(n int) []int {
	var result []int
	for i := 1; i <= n; i++ {
		result = append(result, i)
	}
	return result
}
