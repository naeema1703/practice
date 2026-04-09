package main

import (
	"fmt"
	"strings"
)

func hex(s string) string {

	check := strings.Fields(s)
	for i := 0; i < len(check); i++ {
		if check[i] == "(bin)" {
			if i > 0 {
				return check[i-1]
			}
		} //return check[i-1]

		//return true
		// } else if check[i] == "(bin)" {
		//return true

		if check[i] == "(hex)" {
			if i+1 < len(check) {
				return check[i+1]
			}
		}
	}
	return ""
}
func main() {
	fmt.Println(hex("i have fourty (hex) car"))
	fmt.Println(hex("they are 2 (bin) people here"))
}
