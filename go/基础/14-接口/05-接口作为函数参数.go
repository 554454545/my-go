// 演示接口作为函数参数实现多态: 只要实现了 Reader 接口的类型都可以传入 DoJob
package main

import "fmt"

type Reader interface {
	Read() int
}

type MyReader struct {
	a, b int
}

// Read 是绑定在 *MyReader 上的方法, 签名刚好满足 Reader 接口, 自动实现该接口
func (m *MyReader) Read() int {
	return m.a + m.b
}

// DoJob 只关心参数满足 Reader 规范, 不关心具体是哪个结构体
func DoJob(r Reader) {
	fmt.Printf("myReader is %d\n", r.Read())
}

func main() {
	// 注意: Read 使用的是指针接收者 (*MyReader), 因此需要传指针 &MyReader{2, 5}
	myReader := &MyReader{2, 5}
	DoJob(myReader)
	// myReader is 7
}
