// 演示 defer 配合 recover() 捕获运行时 panic, 防止程序直接崩溃
package main

import "fmt"

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
			// runtime error: integer divide by zero
		}
	}()

	a := 1
	b := 0
	// 除数为 0 触发 panic, 这行不会打印 "result:", 直接跳进上面的 defer recover
	fmt.Println("result:", a/b)
}
