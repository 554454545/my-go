package main

import "fmt"

func main() {
	/* 定义局部变量 */
	var a int = 100

	fmt.Printf("自增前 a 的值为 : %d\n", a)
	// 自增前 a 的值为 : 100

	add(a)

	fmt.Printf("自增后 a 的值 : %d\n", a)
	// 自增后 a 的值 : 100
}

/* 函数定义：自增1 */
func add(a int) {
	a++
	fmt.Printf("add里a的值：%d\n", a)
	// add里a的值：101
}
