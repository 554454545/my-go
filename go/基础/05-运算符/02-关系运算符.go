// 本文件演示: Go 关系运算符 (== != > < >= <=), 比较结果为 bool 类型
package main

import "fmt"

func main() {
	a := 21
	b := 10

	fmt.Println("a == b:", a == b) // false
	fmt.Println("a != b:", a != b) // true
	fmt.Println("a < b :", a < b)  // false
	fmt.Println("a > b :", a > b)  // true
	fmt.Println("a <= b:", a <= b) // false
	fmt.Println("a >= b:", a >= b) // true
}
