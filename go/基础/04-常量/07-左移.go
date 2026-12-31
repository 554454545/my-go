package main

import "fmt"

func main() {
	const (
		i = 1 << iota
		j = 3 << iota
		k // 沿用 3 << iota
		l
	)
	fmt.Println(i, j, k, l)
}
