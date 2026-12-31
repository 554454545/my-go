// 本文件演示: Go 逻辑运算符 (&& 逻辑与, || 逻辑或, ! 逻辑非)
// 注意: 原文示例中 a=true, b=false 时第一行 if (a && b) 条件为 false 不会打印 (原文贴的 4 行输出有笔误)
package main

import "fmt"

func main() {
	a := true
	b := false

	// &&: 两边都为 true 才为 true; 这里 true && false 为 false, 不会进入 if
	if a && b {
		fmt.Println("第一行 - 条件为 true")
	}

	// ||: 任意一边为 true 即为 true; 这里 true || false 为 true
	if a || b {
		fmt.Println("第二行 - 条件为 true")
	}

	// 修改 a 和 b 的值
	a = false
	b = true

	// false && true 为 false, 进入 else 分支
	if a && b {
		fmt.Println("第三行 - 条件为 true")
	} else {
		fmt.Println("第三行 - 条件为 false")
	}

	// !(false) 取反为 true
	if !(a && b) {
		fmt.Println("第四行 - 条件为 true")
	}
}
