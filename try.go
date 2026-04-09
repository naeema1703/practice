package main

import "fmt"

func main() {
	sl := []int{1, 3, 5}
	sl = append(sl, 6, 7, 8, 9)
	fmt.Println(sl)
}
