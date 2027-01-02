// 演示铁律 2: return 拆三步 (1.给返回值赋值 -> 2.执行 defer -> 3.返回结果)
// 对比原文例子 3, 4, 5, 6: 只有「命名返回值 + defer 直接改返回值变量」结果才会被修改
package main

import "fmt"

// 例子 3: 命名返回值 res, defer 里直接改 res++ -> 返回 2
func deferExample3() (res int) {
	num := 1
	defer func() {
		res++
	}()
	return num
}

// 例子 4: 匿名返回值, defer 里改局部变量 num++ 不影响隐式返回值 -> 返回 1
func deferExample4() int {
	var num int
	defer func() {
		num++
	}()
	return 1
}

// 例子 5: 匿名返回值, return num 先把 1 拷贝给隐式返回值, defer 改 num++ 不影响返回值 -> 返回 1
func deferExample5() int {
	num := 1
	defer func() {
		num++
	}()
	return num
}

// 例子 6: 命名返回值 res, 但 defer 改的是局部变量 num++ 而非 res++ -> 仍然返回 1
func deferExample6() (res int) {
	num := 1
	defer func() {
		num++
	}()
	return num
}

func main() {
	fmt.Println("example3:", deferExample3())
	// example3: 2
	fmt.Println("example4:", deferExample4())
	// example4: 1
	fmt.Println("example5:", deferExample5())
	// example5: 1
	fmt.Println("example6:", deferExample6())
	// example6: 1
}
