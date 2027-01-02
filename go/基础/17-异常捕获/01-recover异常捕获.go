// 演示 defer + recover() 捕获 panic, 避免程序崩溃 (使用 err 避免遮蔽内置 error 类型)
package main

import "fmt"

func main() {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("出现了panic,使用recover获取信息:", err)
			// 出现了panic,使用recover获取信息: 出现panic
		}
	}()

	fmt.Println("11111111111")
	// 11111111111
	shouldPanic := true
	if shouldPanic {
		panic("出现panic")
	}
	// 下面这行不会执行: panic 发生后直接跳去执行 defer
	fmt.Println("22222222222")
}
