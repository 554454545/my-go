package main

import "fmt"

func main() {
	if num := 9; num < 10 {
		fmt.Println(num, "小于10")
	} else {
		fmt.Println(num, "大于等于10")
	}
	// 注意：num变量的作用域仅在if-else语句块内
}
