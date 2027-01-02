// 本文件演示: 指针接收者与值接收者的方法定义及调用
// 重点: 指针接收者可直接修改原对象字段; 指针变量和值变量都可以用 . 互相调用两类接收者方法
package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Age   int
	Score int
}

// 指针接收者: 可直接修改原结构体的 Score 字段
func (st *Student) SetScore(score int) {
	st.Score = score
}

// 值接收者: 只读场景, 调用时会拷贝一份副本
func (st Student) GetScore() int {
	return st.Score
}

func main() {
	st := &Student{
		ID:    100,
		Name:  "zhangsan",
		Age:   18,
		Score: 98,
	}

	// 通过指针调用值接收者方法 GetScore
	fmt.Printf("设置前, 学生st的分数是: %d\n", st.GetScore())
	// 设置前, 学生st的分数是: 98

	// 通过指针调用指针接收者方法 SetScore
	st.SetScore(100)

	fmt.Printf("设置后, 学生st的分数是: %d\n", st.GetScore())
	// 设置后, 学生st的分数是: 100
}
