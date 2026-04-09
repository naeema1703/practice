package main

import (
	"fmt"
	"strconv"
	"strings"
)

func hex(s string) int {

	check := strings.Fields(s)
	for i := 0; i < len(check); i++ {
		// 	if check[i] == "(bin)" {
		// 			if i > 0 {
		//  				return check[i-1]
		// 		}
		// 	} //return check[i-1]

		// return true
		// } else if check[i] == "(bin)" {
		// 		//return true

		if check[i] == "(hex)" {
			if i > 0 {
				res, err := strconv.ParseInt(check[i-1], 16, 64)
				if err != nil {
					return 0
				}
				return int(res)
			}
		}
	}
	return 0
}
func main() {
	fmt.Println(hex("i have 1E (hex) car"))
	// 	fmt.Println(hex("they are 2 (bin) people here"))
}
