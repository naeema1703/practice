package main

import (
	"fmt"
	"strings"
)

func m(n string) string {

	check := strings.Fields(n)

	for v := 0; v < len(check); v++ {

		if check[v] == "(up)" {

			check[v-1] = strings.ToUpper(check[v-1])

			check = append(check[:v], check[v+1:]...)

		} else if check[v] == "(low)" {

			check[v-1] = strings.ToLower(check[v-1])

			check = append(check[:v], check[v+1:]...)

		} else if check[v] == "(cap)" {

			check[v-1] = strings.Title(check[v-1])
			check = append(check[:v], check[v+1:]...)
		}
	}

	return strings.Join(check, " ")
}

func main() {
	fmt.Println(m("up me you (up)"))
	fmt.Println(m("me you US (low)"))
	fmt.Println(m("we (cap) are unique (cap) me"))
}
