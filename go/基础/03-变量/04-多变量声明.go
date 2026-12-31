// 本文件演示: 批量声明 var (...) 以及多变量并行赋值与交换
package main

import "fmt"

// 因式分解写法: 多个全局变量共用一个 var 关键字, 写法更整洁
var (
	label = "交换后"
	unit  = "分"
)

func main() {
	// 一行同时声明并初始化多个变量
	var a, b = 5, 7

	// 并行赋值: 先同时算出右侧 b 和 a 的值, 再分别赋给左侧, 无需临时变量即可交换
	a, b = b, a
	fmt.Println(label, a, b, unit)
}
