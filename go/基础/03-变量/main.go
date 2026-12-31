package main

import "fmt"

var (
	globalStr string
	globalInt int
)

func getUser() (string, int) {
	return "张三", 18
}

func newScore() *int {
	score := 10
	return &score
}

func visit() {
	localCount := 0
	localCount++
	globalInt++
	fmt.Printf("局部计数 %d，包级计数 %d\n", localCount, globalInt)
}

func main() {
	// 零值和格式化输出
	var localStr string
	var localInt int
	var ok bool
	var p *int
	var err error
	fmt.Printf("默认 [%v]，带引号 [%q]\n", localStr, localStr)
	fmt.Println(localInt, ok, p == nil, err == nil)

	// 类型推断、赋值和交换
	var a, b = 5, 7
	a, b = b, a
	fmt.Println(a, b)

	// name 已声明，age 是新变量
	name, _ := getUser()
	fmt.Println(name)
	name, age := getUser()
	globalStr = name
	fmt.Println(globalStr, age)

	// 每次调用都会创建新的局部变量
	visit()
	visit()

	// 函数返回后，指针仍然有效
	p = newScore()
	*p = 20
	fmt.Println(*p)
}
