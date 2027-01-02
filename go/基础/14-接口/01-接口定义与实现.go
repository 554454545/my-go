// 演示接口定义、隐式实现, 以及 new(Apple) 指针赋值与 Apple{} 值赋值的对比
package main

import "fmt"

// Phone 定义接口规范: 只要实现了 Call 和 SendMessage 方法, 就自动满足 Phone 接口
type Phone interface {
	Call()
	SendMessage()
}

type Apple struct {
	PhoneName string
}

func (a Apple) Call() {
	fmt.Printf("%s有打电话功能\n", a.PhoneName)
}

func (a Apple) SendMessage() {
	fmt.Printf("%s有发短信功能\n", a.PhoneName)
}

type HuaWei struct {
	PhoneName string
}

func (h HuaWei) Call() {
	fmt.Printf("%s有打电话功能\n", h.PhoneName)
}

func (h HuaWei) SendMessage() {
	fmt.Printf("%s有发短信功能\n", h.PhoneName)
}

func main() {
	// 1. 直接使用结构体变量调用方法
	a := Apple{"apple"}
	b := HuaWei{"huawei"}
	a.Call()
	// apple有打电话功能
	a.SendMessage()
	// apple有发短信功能
	b.Call()
	// huawei有打电话功能
	b.SendMessage()
	// huawei有发短信功能

	// 2. 通过接口变量调用 (方式一: new(Apple) 分配地址, 再用类型断言修改字段)
	var phone Phone
	phone = new(Apple)
	phone.(*Apple).PhoneName = "Apple"
	phone.Call()
	// Apple有打电话功能
	phone.SendMessage()
	// Apple有发短信功能

	// 3. 通过接口变量调用 (方式二: 直接用初始化好的结构体值赋值, 更直观常用)
	phone = Apple{PhoneName: "Apple"}
	phone.Call()
	// Apple有打电话功能
	phone.SendMessage()
	// Apple有发短信功能
}
