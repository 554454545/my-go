// 本文件演示: iota 结合位左移 << 的常见用法
// 重点: 省略表达式时沿用 3 << iota (不是沿用结果 6), 左移 n 位相当于乘以 2 的 n 次方
package main

import "fmt"

func main() {
	const (
		i = 1 << iota // 1 << 0 = 1
		j = 3 << iota // 3 << 1 = 6
		k             // 沿用 3 << iota => 3 << 2 = 12
		l             // 沿用 3 << iota => 3 << 3 = 24
	)

	fmt.Println(i, j, k, l)
}
