package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Bin(n string) string {
	check := strings.Fields(n)

	for v := 0; v < len(check); v++ {
		if check[v] == "(bin)" {
			cas, _ := strconv.ParseInt(check[v-1], 2, 64)
			check[v-1] = strconv.FormatInt(cas, 10)
			check = append(check[:v], check[v+1:]...)

		} else if check[v] == "(hex)" {
			cas, _ := strconv.ParseInt(check[v-1], 16, 64)
			check[v-1] = strconv.FormatInt(cas, 10)
			check = append(check[:v], check[v+1:]...)

		}
	}
	return strings.Join(check, " ")
}

func main() {
	fmt.Println(Bin("is 101010 (bin) a binery number. 1E (hex) files"))
}
