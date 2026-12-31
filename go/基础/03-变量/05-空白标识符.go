// 本文件演示: 空白标识符 _ 的用法
// 重点: Go 声明局部变量不用会编译报错, 用 _ 可以丢弃不需要的返回值
package main

import "fmt"

// getUser 返回两个值: 姓名和年龄
func getUser() (string, int) {
	return "张三", 18
}

func main() {
	// 只想要姓名, 用 _ 丢弃第二个返回值 (年龄)
	name, _ := getUser()
	// 只想要年龄, 用 _ 丢弃第一个返回值 (姓名)
	_, age := getUser()

	fmt.Println("姓名:", name)
	fmt.Println("年龄:", age)
}
