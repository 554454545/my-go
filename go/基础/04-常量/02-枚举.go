// 本文件演示: 用 const 常量块模拟枚举
// 重点: Go 没有 enum 关键字, 通常用 const 给一组状态值起有意义的名字, 提高可读性
package main

import "fmt"

func main() {
	// 定义任务状态枚举
	const (
		Unknown = 0 // 未知
		Success = 1 // 成功
		Fail    = 2 // 失败
	)

	status := Success
	// 用状态名判断比写 status == 1 更易读
	fmt.Println("是否成功:", status == Success)
}
