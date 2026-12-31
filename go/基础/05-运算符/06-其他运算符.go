// 本文件演示: 指针相关的其他运算符 (& 取地址, * 指针解引用)
package main

import "fmt"

func main() {
	a := 4
	var ptr *int // 声明一个指向 int 的指针变量

	// &a 获取变量 a 的内存地址并赋给 ptr
	ptr = &a

	fmt.Printf("a 的值: %d, a 的地址: %p\n", a, ptr)
	// *ptr 通过指针读取它所指向内存中的值
	fmt.Printf("*ptr 的值: %d\n", *ptr)
}
