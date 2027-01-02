// 演示多个 defer 语句按先进后出 (LIFO) 的栈顺序执行
package main

import "fmt"

func defer1() {
	fmt.Println("defer1")
}

func defer2() {
	fmt.Println("defer2")
}

func defer3() {
	fmt.Println("defer3")
}

func main() {
	defer defer1()
	defer defer2()
	defer defer3()
	// 退出时按栈顺序输出:
	// defer3
	// defer2
	// defer1
}
