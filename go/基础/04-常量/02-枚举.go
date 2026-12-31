package main

import "fmt"

func main() {
	const (
		Unknown = 0
		Success = 1
		Fail    = 2
	)
	status := Success
	fmt.Println(status == Success)
}
