// 本文件演示: iota 自增计数器的基本规则
// 重点: 每个新的 const 块都会把 iota 重置为 0; 同一行多个 iota 值相同
package main

import "fmt"

func main() {
	// 第一个 const 块: iota 从 0 开始逐行加 1
	const (
		a = iota // 0
		b        // 1 (省略表达式, 沿用 iota)
		c        // 2
	)

	// 遇到新的 const 块, iota 重新从 0 开始计数
	const (
		x, y = iota, iota // 同一行, x=0, y=0
		z    = iota       // 下一行, z=1
	)

	fmt.Println(a, b, c, x, y, z)
}
