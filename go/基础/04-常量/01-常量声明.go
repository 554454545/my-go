// 本文件演示: 常量的显式类型声明、类型推断和批量声明
// 重点: 常量的值在编译期确定, 运行期间不能被修改
package main

import "fmt"

func main() {
	const a string = "abc" // 显式指定类型
	const b = "def"        // 省略类型, 由编译器自动推断
	const x, y = 10, 20    // 一行声明多个常量

	fmt.Println(a, b, x, y)
}
