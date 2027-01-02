// 演示接口嵌套 (接口组合): 实现外层接口 C 必须同时实现 A, B 以及 C 自身的方法
package main

import "fmt"

type A interface {
	run1()
}

type B interface {
	run2()
}

// C 嵌套了接口 A 和 B, 等价于要求同时实现 run1(), run2(), run3()
type C interface {
	A
	B
	run3()
}

type Runner struct{}

func (r Runner) run1() {
	fmt.Println("run1!!!!")
}

func (r Runner) run2() {
	fmt.Println("run2!!!!")
}

func (r Runner) run3() {
	fmt.Println("run3!!!!")
}

func main() {
	var runner C
	runner = new(Runner)
	runner.run1()
	// run1!!!!
	runner.run2()
	// run2!!!!
	runner.run3()
	// run3!!!!
}
