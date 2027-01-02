// 本文件演示: Go 方法的定义与调用
// 重点: Go 没有 class, 方法就是绑定在结构体上的函数; (st *Student) 是接收者, 相当于 C++ 的 this 指针
package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Age   int
	Score int
}

// 绑定在 *Student 上的方法 GetName
func (st *Student) GetName() string {
	return st.Name
}

func main() {
	st := &Student{
		ID:    100,
		Name:  "zhangsan",
		Age:   18,
		Score: 98,
	}

	fmt.Printf("学生st的姓名是: %s\n", st.GetName())
	// 学生st的姓名是: zhangsan
}
