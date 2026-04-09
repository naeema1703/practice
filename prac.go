package main

import "fmt"

func main() {
	fmt.Println("start")

	defer fmt.Println("deffered")
	fmt.Println("end")
}
