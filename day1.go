package main

import (
	"bufio"
	"fmt"
	"os"
)

func day1() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Enter your full name:")
	if scanner.Scan() {
		input := scanner.Text()

		fmt.Println(input)
	} else {
		fmt.Println("did not found")
	}

}
