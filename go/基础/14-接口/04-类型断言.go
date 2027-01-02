// 演示空接口值的类型断言: value, ok := x.(T)
package main

import "fmt"

func main() {
	// 注意: 接口变量不能直接赋给具体类型变量, 必须先做类型断言
	// var a int = 1
	// var i interface{} = a
	// var b int = i // 编译报错: cannot use i (variable of type interface{}) as int value in variable declaration: need type assertion

	// 1. 安全断言成功 (推荐带 ok 接收结果)
	var x interface{}
	x = 8
	val, ok := x.(int)
	fmt.Printf("val is %d, ok is %t\n", val, ok)
	// val is 8, ok is true

	// 2. 安全断言失败: ok 为 false, val 为目标类型的零值, 不会崩溃
	x = "golang"
	val2, ok2 := x.(int)
	fmt.Printf("val2 is %d, ok2 is %t\n", val2, ok2)
	// val2 is 0, ok2 is false

	// 注意: 如果不写 ok 直接强转:
	// val3 := x.(int) // 运行时会触发 panic: interface conversion: interface {} is string, not int
}
