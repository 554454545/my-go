package main

import "fmt"

// 包级变量用 var 声明，不能使用 :=
var name string = "张三"

func main() {
	var age int = 18
	age = 19
	fmt.Println(name, age)
}
