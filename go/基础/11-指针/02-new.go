package main

import "fmt"

// 以下注释记录 CPU 服务器上的一次实际输出，指针地址可能随运行改变。
func main() {
	s := new(string)
	fmt.Printf("赋值前 s: %p\n", s)
	// 赋值前 s: 0x4ef4d20e020
	fmt.Printf("赋值前 *s: %q\n", *s)
	// 赋值前 *s: ""

	*s = "Golang学习之路"
	fmt.Printf("赋值后 s: %p\n", s)
	// 赋值后 s: 0x4ef4d20e020
	fmt.Printf("赋值后 *s: %q\n", *s)
	// 赋值后 *s: "Golang学习之路"
}
