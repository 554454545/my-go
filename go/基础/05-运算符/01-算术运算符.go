// 本文件演示: Go 算术运算符 (+ - * / % ++ --)
// 重点: Go 中 ++ 和 -- 只能作为独立语句写在变量后面 (如 a++), 不能写 ++a, 也不能参与赋值表达式
package main

import "fmt"

func main() {
	a := 21
	b := 10

	fmt.Println("a + b =", a+b) // 31
	fmt.Println("a - b =", a-b) // 11
	fmt.Println("a * b =", a*b) // 210
	fmt.Println("a / b =", a/b) // 2 (整数相除直接舍去小数部分)
	fmt.Println("a % b =", a%b) // 1 (取余)

	// 自增与自减必须单独成行
	a++
	fmt.Println("a++ 后 =", a) // 22

	a = 21
	a--
	fmt.Println("a-- 后 =", a) // 20
}
