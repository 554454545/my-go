package main

import "fmt"

type State int

const (
	Idle State = iota
	Running
	Paused
	Stopped
)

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
	}
}
func main() {
	state := Idle
	handleState(state)
	state = Running
	handleState(state)
	state = Paused
	handleState(state)
	state = Stopped
	handleState(state)
}
