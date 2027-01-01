package main

import "fmt"

func doSomething() error {
	return fmt.Errorf("操作失败")
}
func main() {
	if err := doSomething(); err != nil {
		// 处理错误
		fmt.Println("发生错误:", err)
		return
	}
}
