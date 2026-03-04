package main

import (
	"fmt"
	"strconv"
	"strings"
)

func modifier(data string) string {
	if data == "" {
		fmt.Println("Error, this is an empty string")
		return ""
	}

	content := strings.Fields(data)
	// var result []string

	for i := 0; i < len(content); i++ {

		// HEX
		if content[i] == "(hex)" && i > 0 {
			hexValue := content[i-1]
			decimalValue, err := strconv.ParseInt(hexValue, 16, 64)
			if err == nil {
				content[i-1] = strconv.FormatInt(decimalValue, 10)
				content = append(content[:i], content[i+1:]...)
			}
		}

		// BIN
		if content[i] == "(bin)" && i > 0 {
			binValue := content[i-1]
			decimalValue, err := strconv.ParseInt(binValue, 2, 64)
			if err == nil {
				content[i-1] = strconv.FormatInt(decimalValue, 10)
				content = append(content[:i], content[i+1:]...)
			}
		}

		//UPPER
		if strings.HasPrefix(content[i], "(up") {
			n := 1

			if strings.Contains(content[i], ",") {
				clean := strings.Trim(content[i], "()")
				part := strings.Split(clean, ",")

				if len(part) == 2 {
					new := strings.TrimSpace(part[1])
					num, err := strconv.Atoi(new)
					if err == nil {
						n = num
					}
				}
			}

			if n > len(content) {
				n = len(content)
			}

			for k := 0; k < n; k++ {
				content[i-1-k] = strings.ToUpper(content[i-1-k])
			}
			content = append(content[:i], content[i+1:]...)
			i--
		}

		//LOWER
		if strings.HasPrefix(content[i], "(low") {
			n := 1

			if strings.Contains(content[i], ",") {
				clean := strings.Trim(content[i], "()")
				part := strings.Split(clean, ",")

				if len(part) == 2 {
					new := strings.TrimSpace(part[1])
					num, err := strconv.Atoi(new)
					if err == nil {
						n = num
					}
				}
			}

			if n > len(content) {
				n = len(content)
			}

			for k := 0; k < n; k++ {
				content[i-1-k] = strings.ToLower(content[i-1-k])
			}
			content = append(content[:i], content[i+1:]...)
			i--
		}

		//CAPITALIZE
		if strings.HasPrefix(content[i], "(cap") {
			n := 1

			if strings.Contains(content[i], ",") {
				clean := strings.Trim(content[i], "()")
				part := strings.Split(clean, ",")

				if len(part) == 2 {
					new := strings.TrimSpace(part[1])
					num, err := strconv.Atoi(new)
					if err == nil {
						n = num
					}
				}
			}

			if n > len(content) {
				n = len(content)
			}

			for k := 0; k < n; k++ {
				word := strings.ToLower(content[i-1-k])
				content[i-1-k] = strings.ToUpper(string(word[0])) + word[1:]
			}
			content = append(content[:i], content[i+1:]...)
			i--
		}
	}
	return strings.Join(content, " ")

}

func main() {
	input := "this is so exciting (cap,4)"
	result := modifier(input)			

	fmt.Println("Input:", input)
	fmt.Println("Output:", result)
}
