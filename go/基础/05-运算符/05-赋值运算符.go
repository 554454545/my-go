// 本文件演示: Go 常用赋值运算符 (= += -= *= /= %= <<= >>= &= ^= |=)
package main

import "fmt"

func main() {
	a := 21
	c := a
	fmt.Println("c = a   =>", c) // 21

	c += a // 等价于 c = c + a
	fmt.Println("c += a  =>", c) // 42

	c -= a // 等价于 c = c - a
	fmt.Println("c -= a  =>", c) // 21

	c *= a // 等价于 c = c * a
	fmt.Println("c *= a  =>", c) // 441

	c /= a // 等价于 c = c / a
	fmt.Println("c /= a  =>", c) // 21

	c = 200
	c <<= 2 // 左移 2 位再赋值 (200 * 4 = 800)
	fmt.Println("c <<= 2 =>", c)

	c >>= 2 // 右移 2 位再赋值 (800 / 4 = 200)
	fmt.Println("c >>= 2 =>", c)

	c &= 2 // 按位与后赋值
	fmt.Println("c &= 2  =>", c)

	c ^= 2 // 按位异或后赋值
	fmt.Println("c ^= 2  =>", c)

	c |= 2 // 按位或后赋值
	fmt.Println("c |= 2  =>", c)
}
