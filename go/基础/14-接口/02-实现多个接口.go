// 演示一个结构体同时实现多个接口 (隐式实现, 无需 implements)
package main

import "fmt"

type MyWriter interface {
	MyWriter(s string)
}

type MyRead interface {
	MyReader()
}

// MyWriteReader 同时拥有 MyWriter 和 MyReader 两个方法, 因此同时实现了两个接口
type MyWriteReader struct {
}

func (r MyWriteReader) MyWriter(s string) {
	fmt.Printf("call MyWriteReader MyWriter %s\n", s)
}

func (r MyWriteReader) MyReader() {
	fmt.Printf("call MyWriteReader MyReader\n")
}

func main() {
	// 用指针赋值给 MyRead 接口变量
	var myRead MyRead
	myRead = new(MyWriteReader)
	myRead.MyReader()
	// call MyWriteReader MyReader

	// 用结构体值赋值给 MyWriter 接口变量
	var myWriter MyWriter
	myWriter = MyWriteReader{}
	myWriter.MyWriter("hello")
	// call MyWriteReader MyWriter hello
}
