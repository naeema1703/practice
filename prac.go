package main

import "fmt"

func main() {
	// 	fmt.Println("start")

	// 	defer fmt.Println("deffered")
	// 	fmt.Println("end")
	// }

	fmt.Println("welcome: to the mentorship project")

	for {
		var name string
		fmt.Println("Enter Surname Name")
		fmt.Scan(&name)
		fmt.Println("Now You Can Input Name")
		fmt.Scan(&name)

		var age int
		fmt.Println("How Old Are You")
		fmt.Scan(&age)

		if age <= 17 {
			fmt.Println("Not Eligible Try Again Next year")
			continue
		} else {
			fmt.Println("you are eligible")
		}

		var city string

		fmt.Println("Which City Are You Coming From")
		fmt.Scan(&city)

		var DOB int
		fmt.Println("enter your year of birth")
		fmt.Scan(&DOB)

		if DOB > 2008 {

			fmt.Println("You Are Not Up To Our Requirement")
			continue
		}
		fmt.Println("You Are Eligible")
	}
}
