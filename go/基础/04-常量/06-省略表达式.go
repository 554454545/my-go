package main

import "fmt"

func main() {
	const (
		a = iota
		b // 沿用 iota，按当前声明的序号求值
		c
		d = "ha"
		e // 沿用 "ha"
		f = 100
		g        // 沿用 100
		h = iota // 前面已有七条声明
		i
	)
	fmt.Println(a, b, c, d, e, f, g, h, i)
}
