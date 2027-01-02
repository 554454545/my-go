// 本文件演示: Go 通过结构体嵌入 (组合) 复用父结构体的字段与方法
// 重点: Go 没有类继承 (extends), 采用「组合优于继承」, 匿名嵌入 People 后 Student 可直接调用 st.GetName()
package main

import "fmt"

type People struct {
	Name string
	Age  int
}

func (p *People) GetName() string {
	return p.Name
}

type Student struct {
	ID     int
	Score  int
	People // 匿名嵌入 People, 直接复用其字段 (Name, Age) 和方法 (GetName)
}

func (st *Student) SetScore(score int) {
	st.Score = score
}

func (st Student) GetScore() int {
	return st.Score
}

func main() {
	st := &Student{
		ID:    100,
		Score: 98,
		People: People{
			Name: "zhangsan",
			Age:  18,
		},
	}

	fmt.Printf("学生st的分数是: %d\n", st.GetScore())
	// 学生st的分数是: 98

	// 直接调用嵌入结构体 People 的方法
	fmt.Printf("学生st的姓名是: %s\n", st.GetName())
	// 学生st的姓名是: zhangsan
}
