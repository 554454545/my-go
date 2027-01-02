package main

import "fmt"

// 声明一个函数类型
type fc func(int) int

func main() {
	CallBack(1, callBack) // 传入函数本身
}

func CallBack(x int, f fc) {
	f(x) // 调用传入的函数
}

func callBack(x int) int {
	fmt.Printf("我是回调，x：%d\n", x)
	// 我是回调，x：1
	return x
}
