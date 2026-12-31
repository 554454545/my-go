// 本文件演示: Go 变量的基本声明方式 (包级变量 vs 局部变量)
// 重点: 函数外部 (包级作用域) 不能使用 :=, 必须使用 var 声明
package main

import "fmt"

// 包级变量 (全局变量): 作用域覆盖整个包, 只能用 var 声明
var name string = "张三"

func main() {
	// 函数内部使用 var 显式指定类型并初始化
	var age int = 18
	// 修改已声明变量的值 (使用 =, 不是 :=)
	age = 19

	fmt.Println(name, age)
}
