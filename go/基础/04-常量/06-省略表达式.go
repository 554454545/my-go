// 本文件演示: const 块中省略赋值表达式与 iota 中断恢复的规则
// 重点:
// 1. 同一 const 块中每多一行常量声明, iota 就加 1 (不管这一行用没用 iota)
// 2. 省略赋值时, 沿用的是「上一行的表达式」, 而不是「上一行的计算结果」
package main

import "fmt"

func main() {
	const (
		a = iota // 0 (iota=0)
		b        // 1 (沿用 iota, iota=1)
		c        // 2 (沿用 iota, iota=2)
		d = "ha" // "ha" (独立值, 但 iota 仍在计数 = 3)
		e        // "ha" (沿用 "ha", iota=4)
		f = 100  // 100 (iota=5)
		g        // 100 (沿用 100, iota=6)
		h = iota // 7 (恢复使用 iota, 此时 iota 已累加到 7)
		i        // 8 (沿用 iota, iota=8)
	)

	fmt.Println(a, b, c, d, e, f, g, h, i)
}
