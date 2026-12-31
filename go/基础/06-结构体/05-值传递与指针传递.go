// 本文件演示: 结构体「值」与「指针」传参的本质区别
// 重点: 值传递会拷贝副本 (修改不影响原变量), 指针传递共享同一份内存 (可直接修改原对象)
package main

import "fmt"

type Student struct {
	Name  string
	Score int
}

// 值传递: 修改的是拷贝出来的副本, 不会影响调用方的原结构体
func updateByValue(st Student) {
	st.Score = 60
}

// 指针传递: 修改的是指针指向的原结构体
func updateByPointer(st *Student) {
	st.Score = 100
}

func main() {
	st := Student{
		Name:  "zhangsan",
		Score: 80,
	}

	updateByValue(st)
	fmt.Println("值传递后原分数:", st.Score) // 仍是 80

	updateByPointer(&st)
	fmt.Println("指针传递后原分数:", st.Score) // 变为 100

	// 注意: 未初始化的结构体指针零值为 nil, 直接访问字段会导致 panic
	var nilPtr *Student
	fmt.Println("未初始化指针是否为 nil:", nilPtr == nil)
}
