// 本文件演示: 运算符优先级与括号的作用
// 重点: 实际开发中不建议死记复杂优先级表, 容易混淆时直接加 () 明确运算顺序
package main

import "fmt"

func main() {
	a := 20
	b := 10
	c := 15
	d := 5

	// 先算 (a + b) = 30, 再 * c = 450, 最后 / d = 90
	e := (a + b) * c / d
	fmt.Println("(a + b) * c / d   =", e)

	// 先算 ((a + b) * c) = 450, 再 / d = 90
	e = ((a + b) * c) / d
	fmt.Println("((a + b) * c) / d =", e)

	// 先算 (a + b) = 30 和 (c / d) = 3, 再相乘 = 90
	e = (a + b) * (c / d)
	fmt.Println("(a + b) * (c / d) =", e)

	// 乘除优先级高于加减: 先算 (b * c) / d = 30, 再加 a = 50
	e = a + (b*c)/d
	fmt.Println("a + (b * c) / d   =", e)
}
