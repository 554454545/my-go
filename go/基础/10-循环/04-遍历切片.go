package main

import "fmt"

func main() {
	strAry := []string{"aa", "bb", "cc", "dd", "ee"}
	sliceAry := strAry[1:3]
	for i, str := range sliceAry {
		fmt.Printf("slice i %d, str %s\n", i, str)
	}
}
