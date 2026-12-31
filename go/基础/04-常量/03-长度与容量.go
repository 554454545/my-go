package main

import "fmt"

func main() {
	s := make([]int, 3, 5)
	const size = cap([5]int{})
	fmt.Println(len(s), cap(s), size)
}
