// 本文件演示: 局部变量与包级变量 (全局变量) 的生命周期区别
// 重点: 作用域管空间 (在哪能访问), 生命周期管时间 (在内存里活多久)
package main

import "fmt"

// 包级变量: 生命周期贯穿整个程序运行期间, 值会一直保留
var globalInt int

func visit() {
	// 局部变量: 每次调用 visit() 都会重新创建并初始化为 0, 函数结束即回收
	localCount := 0
	localCount++
	globalInt++
	fmt.Printf("局部计数: %d, 包级计数: %d\n", localCount, globalInt)
}

func main() {
	// 连续调用两次: 局部计数始终是 1, 包级计数会从 1 累加到 2
	visit()
	visit()
}
