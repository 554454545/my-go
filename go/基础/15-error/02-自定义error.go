// 演示自定义 error: 结构体实现内置 error 接口的 Error() string 方法, 并用类型断言提取 code 和 msg
package main

import "fmt"

// MyError 自定义错误结构体, 同时携带错误码和错误信息
type MyError struct {
	code int
	msg  string
}

// 实现 Go 内置 error 接口的 Error() string 方法 (无需手动定义 error 接口, 自动认亲)
func (m MyError) Error() string {
	return fmt.Sprintf("code:%d,msg:%v", m.code, m.msg)
}

func NewError(code int, msg string) error {
	return MyError{
		code: code,
		msg:  msg,
	}
}

// 通过安全类型断言从 error 接口拆箱出 MyError, 读取 code 字段
func Code(err error) int {
	if e, ok := err.(MyError); ok {
		return e.code
	}
	return -1
}

// 通过安全类型断言从 error 接口拆箱出 MyError, 读取 msg 字段
func Msg(err error) string {
	if e, ok := err.(MyError); ok {
		return e.msg
	}
	return ""
}

func main() {
	err := NewError(100, "test MyError")
	fmt.Println(err)
	// code:100,msg:test MyError
	fmt.Printf("code is %d, msg is %s\n", Code(err), Msg(err))
	// code is 100, msg is test MyError
}
