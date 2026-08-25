package prompting

import (
	// "errors"
	"bufio"
	"fmt"
	"os"
)

func StartingMessage() string {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\n=================================")
	fmt.Println("Hello, and welcome to DeepSwing.")
	fmt.Println("================================")

	fmt.Print("\nWhat would you like to work on today? ")

	scanner.Scan()

	prompt := scanner.Text()
	return prompt
}
