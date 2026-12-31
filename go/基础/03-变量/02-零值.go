// 本文件演示: 变量只声明不赋值时的默认零值, 以及 %v 和 %q 的区别
// 重点: 数值默认 0, bool 默认 false, string 默认 "", 指针/切片/map/接口等默认 nil
package main

import "fmt"

func main() {
	// 只声明不赋值, Go 会自动赋予各自类型的零值
	var localStr string // 零值: "" (空字符串)
	var localInt int    // 零值: 0
	var ok bool         // 零值: false
	var p *int          // 零值: nil (空指针)
	var err error       // 零值: nil (接口零值)

	// %v 按默认格式输出 (空字符串看不出来), %q 会带双引号输出 ("") 更直观
	fmt.Printf("默认 [%v], 带引号 [%q]\n", localStr, localStr)
	fmt.Println(localInt, ok, p == nil, err == nil)
}
