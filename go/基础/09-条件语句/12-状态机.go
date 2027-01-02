package main

import "fmt"

// 1. 定义类型。State 的底层类型是 int。
type State int

// 2. 定义四个 State 类型的常量，后面三项沿用 State = iota。
const (
	Idle State = iota
	Running
	Paused
	Stopped
)

// 3. state 是参数名，State 是参数类型。这里只显示当前状态。
func handleState(state State) {
	switch state {
	case Idle:
		fmt.Println("系统空闲中")
	case Running:
		fmt.Println("系统运行中")
	case Paused:
		fmt.Println("系统已暂停")
	case Stopped:
		fmt.Println("系统已停止")
	default:
		fmt.Println("未知状态")
	}
}

// 4. 补充练习：只有运行中的系统才能暂停。
func pause(state State) State {
	if state == Running {
		return Paused
	}
	return state
}

func main() {
	// 声明变量，并用 Idle 初始化。
	var state State = Idle
	handleState(state)

	// 空闲时请求暂停，状态保持不变。
	state = pause(state)
	handleState(state)

	state = Running
	handleState(state)

	// 运行时请求暂停，将返回的新状态写回变量。
	state = pause(state)
	handleState(state)

	state = Stopped
	handleState(state)
}
