package main

import "fmt"

func main() {
	const (
		a = iota
		b
		c
	)
	// 新的常量块重新计数
	const (
		x, y = iota, iota
		z    = iota
	)
	fmt.Println(a, b, c, x, y, z)
}
