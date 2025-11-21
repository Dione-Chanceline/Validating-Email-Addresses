package main

import (
	"fmt"
	"strings"
)

func main() {
	var userEmail string

	fmt.Println("Welcome! please enter your email: ")
	fmt.Scan(&userEmail)

	var count = 0

	for _, letter := range userEmail {

		if letter == '@' {
			count++

		}
	}
	if count == 0 || count > 1 {
		fmt.Println("Your email is invalid")
		return
	}

	parts := strings.Split(userEmail, "@")

	userName := parts[0]
	domain := parts[1]

	if userName == "" || domain == "" {
		fmt.Println("Invalid email: username or domain is missing")
		return
	}

	if strings.Contains(userName, "..") {
		fmt.Println("Invalid email: consecutive dots in username '..'")
		return
	}

	if strings.HasPrefix(userName, ".") ||
		strings.HasPrefix(userName, "-") ||
		strings.HasSuffix(userName, ".") ||
		strings.HasSuffix(userName, "-") {

		fmt.Print("invalid email")
		return
	}
	if !(strings.HasSuffix(domain, ".com") ||
		strings.HasSuffix(domain, ".net") ||
		strings.HasSuffix(domain, ".org")) {

		fmt.Print("Invalid email")
		return
	}
	fmt.Print("Valid email")

}
