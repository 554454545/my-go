// 本文件演示: 结构体的值列表初始化
// 重点: 必须按结构体字段定义顺序传齐所有值, 个数和类型都必须严格匹配, 否则编译报错
package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Age   int
	Score int
}

func main() {
	// 按 ID -> Name -> Age -> Score 顺序依次传入 4 个值
	st := Student{
		101,
		"lisi",
		20,
		97,
	}

	fmt.Printf("学生 st: %v\n", st)
}
