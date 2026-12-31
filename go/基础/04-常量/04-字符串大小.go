// 本文件演示: 字符串的 len() 字节长度 vs unsafe.Sizeof() 结构体头部大小
// 重点: len() 算内容字节数 (UTF-8 下一个汉字占 3 字节), unsafe.Sizeof() 算字符串头 (Data指针8字节 + Len8字节 = 16字节)
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	const (
		a = "abc"
		b = len(a)           // 内容字节数: 3
		c = unsafe.Sizeof(a) // 64 位系统下字符串头大小固定为 16 字节
	)

	// 无论字符串内容多长, unsafe.Sizeof 都是 16 字节; "你好" 两个汉字占 6 字节
	fmt.Println("a:", a, "len(a):", b, "sizeof(a):", c)
	fmt.Println("len(你好):", len("你好"), "sizeof(你好):", unsafe.Sizeof("你好"))
}
