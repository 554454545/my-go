// 演示空接口 interface{} (Go 1.18+ 等价别名 any) 可以存放任意类型的值
package main

import "fmt"

func main() {
	// 空接口没有任何方法要求, 所以任何类型都默认实现了它
	var anyVal interface{}

	anyVal = 10
	fmt.Println(anyVal)
	// 10

	anyVal = "golang"
	fmt.Println(anyVal)
	// golang

	anyVal = true
	fmt.Println(anyVal)
	// true
}
