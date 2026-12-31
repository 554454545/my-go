// 本文件演示: 结构体的键值对初始化 (最推荐的初始化方式)
// 重点: 按「字段名: 值」初始化, 顺序可任意调整, 未写的字段自动取零值
package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Age   int
	Score int
}

func main() {
	// 给出全部字段
	st1 := Student{
		ID:    100,
		Name:  "zhangsan",
		Age:   18,
		Score: 98,
	}

	// 只给部分字段, 未指定的 Age 和 Score 自动为零值 0
	st2 := Student{
		ID:   102,
		Name: "wangwu",
	}

	fmt.Printf("学生 st1: %v\n", st1)
	fmt.Printf("学生 st2: %+v\n", st2)
}
