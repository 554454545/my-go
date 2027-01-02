package main

import "fmt"

func main() {
	dic := map[string]int{"apple": 1, "watermelon": 2}
	for key := range dic {
		fmt.Println(key)
	}
	for _, value := range dic {
		fmt.Println(value)
	}
}
