// 本文件演示: 函数返回局部变量指针时的内存逃逸现象
// 重点: C++ 返回局部变量地址会悬空报错, Go 编译器通过逃逸分析把变量分配到堆上, 由 GC 管理, 完全安全
package main

import "fmt"

// newScore 返回局部变量 score 的地址
// 编译器发现外部还要继续使用 score, 会自动让它逃逸到堆上延长生命周期
func newScore() *int {
	score := 10
	return &score
}

func main() {
	// newScore 已执行结束, 但仍可安全通过指针 p 读写 score
	p := newScore()
	fmt.Println("初始值:", *p)

	// 通过指针修改堆上的值
	*p = 20
	fmt.Println("修改后:", *p)
}
