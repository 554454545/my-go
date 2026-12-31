package main

import "fmt"

// 一组变量可以共用一个 var
var (
	label = "交换后"
	unit  = "分"
)

func main() {
	var a, b = 5, 7
	// 先计算右侧，再同时赋值
	a, b = b, a
	fmt.Println(label, a, b, unit)
}
