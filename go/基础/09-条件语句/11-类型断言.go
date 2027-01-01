package main

import "fmt"

func main() {
	var x any = 25.0
	if v, ok := x.(float64); ok {
		fmt.Println(v + 10)
	}
}
