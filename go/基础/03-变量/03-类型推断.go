package main

import "fmt"

func main() {
	var age = 18
	name := "张三"
	fmt.Printf("%T %T\n", age, name)

	// 同一作用域内，:= 左侧至少有一个新变量
	age, score := 19, 95
	fmt.Println(name, age, score)
}
