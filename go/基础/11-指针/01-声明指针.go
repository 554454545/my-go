package main

import "fmt"

// 以下注释记录 CPU 服务器上的一次实际输出，指针地址可能随运行改变。
func main() {
	var a *int
	fmt.Printf("赋值前 a: %v\n", a)
	// 赋值前 a: <nil>

	var b int = 3
	a = &b // 取 b 的地址
	fmt.Printf("赋值后 a: %p\n", a)
	// 赋值后 a: 0x1b36e6000008
	fmt.Printf("a 指向的内容: %v\n", *a) // 解引用
	// a 指向的内容: 3
}
