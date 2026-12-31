package main

import "fmt"

var globalInt int

func visit() {
	localCount := 0
	localCount++
	globalInt++
	fmt.Printf("局部计数 %d，包级计数 %d\n", localCount, globalInt)
}

func main() {
	// 局部计数每次重新开始，包级计数持续累加
	visit()
	visit()
}
