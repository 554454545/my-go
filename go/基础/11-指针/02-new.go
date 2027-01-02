package main

import "fmt"

func main() {
	s := new(string)
	fmt.Printf("赋值前 s: %p\n", s)
	fmt.Printf("赋值前 *s: %q\n", *s)

	*s = "Golang学习之路"
	fmt.Printf("赋值后 s: %p\n", s)
	fmt.Printf("赋值后 *s: %q\n", *s)
}
