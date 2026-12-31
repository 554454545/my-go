// 本文件演示: 省略类型由编译器自动推断 (var 和 := 短变量声明)
// 重点: := 只能在函数内部使用, 且左侧至少要有一个新变量
package main

import "fmt"

func main() {
	// 根据右侧值自动推断类型: age 为 int, name 为 string
	var age = 18
	name := "张三"

	// %T 打印变量的实际类型
	fmt.Printf("age 类型: %T, name 类型: %T\n", age, name)

	// 同一作用域内使用 := 时, age 是已有变量 (重新赋值), score 是新变量 (声明)
	age, score := 19, 95
	fmt.Println(name, age, score)
}
