package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	for {
		var mainChoice string
		fmt.Println("\n=== MAIN MENU ===")
		fmt.Println("1. Calculator")
		fmt.Println("2. Number Converter")
		fmt.Println("3. Text Transformer")
		fmt.Println("4. Exit")
		fmt.Scanln(&mainChoice)

		switch mainChoice {

		// ================= CALCULATOR =================
		case "1":
			for {
				var choice string
				fmt.Println("\nCalculator:\n 1.Addition\n 2.Subtraction\n 3.Multiplication\n 4.Division\n 5.Back")
				fmt.Scanln(&choice)

				switch choice {
				case "1":
					var a, b float64
					fmt.Println("Input the values:")
					_, err := fmt.Scanln(&a, &b)
					if err != nil {
						fmt.Println("invalid input... try again")
					}
					fmt.Println("Result:", a+b)

				case "2":
					var a, b float64
					fmt.Println("Input the values:")
					_, err := fmt.Scanln(&a, &b)
					if err != nil {
						fmt.Println("Invalid input... Please try again")
					}
					fmt.Println("Result:", a-b)

				case "3":
					var a, b float64
					fmt.Println("Input the values:")
					_, err := fmt.Scanln(&a, &b)
					if err != nil {
						fmt.Println("Invalid inputs... Try again")
					}
					fmt.Println("Result:", a*b)

				case "4":
					var a, b float64
					fmt.Println("Input the values")
					_, err := fmt.Scanln(&a, &b)
					if err != nil {
						fmt.Println("Invalid Inputs... Please try again")
					}
					if b == 0 {
						fmt.Println("Can't be divided by zero... Try again")
						continue
					}
					fmt.Println("Result:", a/b)

				case "5":
					break
				}

				if choice == "5" {
					break
				}
			}

		// ================= NUMBER CONVERTER =================
		case "2":
			for {
				var operations string
				fmt.Println("\nNumber Converter:\n 1.Hex\n 2.Binary\n 3.Decimal\n 4.Back")
				fmt.Scanln(&operations)

				switch operations {
				case "1":
					var input string
					fmt.Println("Input the values to be converted")
					fmt.Scanln(&input)

					decimal, err := strconv.ParseInt(input, 16, 64)
					if err != nil {
						fmt.Println("Invalid hexadecimal input... Try again")
						continue
					}
					fmt.Println("Result:", decimal)

				case "2":
					var input string
					fmt.Println("Enter the values to be converted")
					fmt.Scanln(&input)

					decimal, err := strconv.ParseInt(input, 2, 64)
					if err != nil {
						fmt.Println("Invalid Binary number input.. Try again")
						continue
					}
					fmt.Println("Result:", decimal)

				case "3":
					var input string
					fmt.Println("Input the values to be converted")
					fmt.Scanln(&input)

					decimal, err := strconv.ParseInt(input, 10, 64)
					if err != nil {
						fmt.Println("Invalid value.. Try again")
						continue
					}
					binary := strconv.FormatInt(decimal, 2)
					hexadecimal := strconv.FormatInt(decimal, 16)

					fmt.Println("Result (Binary):", binary)
					fmt.Println("Result (Hexadecimal):", strings.ToUpper(hexadecimal))

				case "4":
					break
				}

				if operations == "4" {
					break
				}
			}

		// ================= TEXT TRANSFORMER =================
		case "3":
			for {
				var options string
				fmt.Println("\nText Tools:\n 1.ToUpper\n 2.ToLower\n 3.Capitalize\n 4.TitleCase\n 5.SnakeCase\n 6.ReverseWord\n 7.Back")
				fmt.Scanln(&options)

				scanner := bufio.NewScanner(os.Stdin)

				switch options {

				case "1":
					fmt.Println("INPUT TEXT:")
					scanner.Scan()
					fmt.Println("Output:", strings.ToUpper(scanner.Text()))

				case "2":
					fmt.Println("INPUT TEXT:")
					scanner.Scan()
					fmt.Println("Output:", strings.ToLower(scanner.Text()))

				case "3":
					fmt.Println("INPUT TEXT:")
					scanner.Scan()
					text := strings.ToLower(scanner.Text())
					fmt.Println("Output:", strings.Title(text))

				case "4":
					fmt.Println("INPUT TEXT:")
					scanner.Scan()
					words := scanner.Text()

					smallWords := map[string]bool{
						"a": true, "an": true, "the": true,
						"and": true, "but": true, "or": true,
						"for": true, "nor": true,
						"on": true, "at": true, "to": true, "by": true,
						"in": true, "of": true, "up": true,
						"as": true, "is": true, "it": true,
					}

					wordList := strings.Fields(strings.ToLower(words))
					for i, word := range wordList {
						if i == 0 || !smallWords[word] {
							wordList[i] = strings.ToUpper(word[:1]) + word[1:]
						}
					}
					fmt.Println("Output:", strings.Join(wordList, " "))

				case "5":
					fmt.Println("INPUT TEXT:")
					scanner.Scan()
					input := strings.ToLower(scanner.Text())

					var result []rune
					for _, r := range input {
						if unicode.IsLetter(r) || unicode.IsDigit(r) {
							result = append(result, r)
						} else if unicode.IsSpace(r) {
							result = append(result, '_')
						}
					}

					var clean []rune
					prev := false
					for _, r := range result {
						if r == '_' {
							if !prev {
								clean = append(clean, r)
							}
							prev = true
						} else {
							clean = append(clean, r)
							prev = false
						}
					}

					fmt.Println("Output:", strings.Trim(string(clean), "_"))

				case "6":
					fmt.Println("INPUT TEXT:")
					scanner.Scan()
					words := scanner.Text()

					var result []rune
					var word []rune

					for _, r := range words {
						if unicode.IsSpace(r) {
							for i := len(word) - 1; i >= 0; i-- {
								result = append(result, word[i])
							}
							word = []rune{}
							result = append(result, r)
						} else {
							word = append(word, r)
						}
					}

					for i := len(word) - 1; i >= 0; i-- {
						result = append(result, word[i])
					}

					fmt.Println("Output:", string(result))

				case "7":
					break
				}

				if options == "7" {
					break
				}
			}

		case "4":
			fmt.Println("Goodbye 👋")
			return
		}
	}
}