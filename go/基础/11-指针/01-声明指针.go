package main

import "fmt"

func main() {
	var a *int
	fmt.Printf("赋值前 a: %v\n", a)

	var b int = 3
	a = &b // 取 b 的地址
	fmt.Printf("赋值后 a: %p\n", a)
	fmt.Printf("a 指向的内容: %v\n", *a) // 解引用
}
