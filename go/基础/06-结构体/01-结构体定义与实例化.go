// 本文件演示: 结构体的类型定义 (type) 与变量实例化 (var / :=)
// 重点: type 用来定义新类型 (图纸), var 和 := 用来创建变量实例 (房子)
package main

import "fmt"

// 使用 type 定义名为 Student 的结构体类型
type Student struct {
	ID    int
	Name  string
	Age   int
	Score int
}

func main() {
	// 1. 使用 var 声明结构体变量, 所有字段自动取各自类型的零值
	var st1 Student
	fmt.Printf("零值实例 st1: %+v\n", st1)

	// 2. 使用 := 声明并初始化结构体变量
	st2 := Student{
		ID:    100,
		Name:  "zhangsan",
		Age:   18,
		Score: 98,
	}
	fmt.Printf("完整实例 st2: %+v\n", st2)

	// 3. 匿名结构体: 临时用一次时可以不写 type, 直接声明并初始化
	tmp := struct {
		Name string
	}{
		Name: "临时学生",
	}
	fmt.Printf("匿名结构体 tmp: %+v\n", tmp)
}
