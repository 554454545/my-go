package main

import "fmt"

// 返回局部变量的地址是安全的，编译器会分析它的生命周期。
func newScore() *int {
	score := 10
	return &score
}

func main() {
	// 函数已返回，仍能通过指针读写 score
	p := newScore()
	fmt.Println(*p)
	*p = 20
	fmt.Println(*p)
}
