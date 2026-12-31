// 本文件演示: len() 获取长度、cap() 获取容量, 以及编译期常量表达式
// 重点: 只有编译期能确定的表达式 (如数组长度/容量、字符串常量 len) 才能赋给 const
package main

import "fmt"

func main() {
	// 创建一个长度 len=3, 容量 cap=5 的切片 (运行期变量, 不能赋给 const)
	s := make([]int, 3, 5)

	// 数组长度在编译期固定, 因此 cap([5]int{}) 可以作为常量
	const size = cap([5]int{})

	fmt.Printf("切片 len=%d, cap=%d, 数组常量容量=%d\n", len(s), cap(s), size)
}
