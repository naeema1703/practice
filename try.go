package main

import "fmt"

func main() {
	// 	sl := []int{1, 3, 5}
	// 	sl = append(sl, 6, 7, 8, 9)
	// 	fmt.Println(sl)

	// l2e := []string{"me", "you", "us"}
	// l2e = append(l2e, "we")
	// fmt.Println(l2e)

	// list := []string{}
	// for v := 0; v <= 5; v++ {
	// 	list = append(list, "me")
	// }
	// fmt.Println
	// naeema := []string{"me", "and", "you"}
	// newSlice := []string{}
	// newSlice = append(newSlice, naeema[0], naeema[2])
	// fmt.Println(newSlice)
	// m := []string{"cat", "dog", "fish", "bird", "lion"}
	// nSlice := []string{}

	// nSlice = append(nSlice, m[2], m[4])
	// fmt.Println(nSlice)

	try := []int{10, 20, 30, 40, 50, 60, 70}
	newSlice := []int{}
	for i := 3; i <= 6; i++ {
		newSlice = append(newSlice, try[i])
	}
	fmt.Println(newSlice)

}
