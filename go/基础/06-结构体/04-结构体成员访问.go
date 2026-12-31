// 本文件演示: 使用点号 . 访问结构体成员 (值变量与指针变量写法相同)
// 重点: Go 没有 C++ 的 -> 运算符, 指针访问 st2.Score 时编译器会自动转成 (*st2).Score
package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Age   int
	Score int
}

func main() {
	// st1 是结构体值变量
	st1 := Student{
		ID:    100,
		Name:  "zhangsan",
		Age:   18,
		Score: 98,
	}
	fmt.Printf("学生1的姓名是: %s\n", st1.Name)

	// st2 是结构体指针 (*Student), 依然直接用 . 访问字段
	st2 := &Student{
		ID:    101,
		Name:  "lisi",
		Age:   20,
		Score: 97,
	}
	fmt.Printf("学生2的分数是: %d\n", st2.Score)
}
