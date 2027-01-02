package main

import "fmt"

func main() {
	oldMap := map[string]int{"apple": 1, "watermelon": 2}
	newMap := make(map[string]int)
	for key, value := range oldMap {
		newMap[key] = value
	}
	fmt.Println(newMap)
}
