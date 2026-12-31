package main

import (
	"fmt"
	"unsafe"
)

func main() {
	const (
		a = "abc"
		b = len(a)
		c = unsafe.Sizeof(a)
	)
	fmt.Println(a, b, c, len("你好"), unsafe.Sizeof("你好"))
}
