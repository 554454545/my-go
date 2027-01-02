package main

import "fmt"

func main() {
	j := 0
	for {
		if j == 5 {
			break
		}
		fmt.Println(j)
		j++
	}
}
