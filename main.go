package main

import (
	// "log"
	"fmt"

	prompting "github.com/jmontour15/DeepSwing2/user_interface"
)

func main() {
	var userPrompt string = prompting.StartingMessage()
	fmt.Printf("\n%s", userPrompt)
	fmt.Print("\n\n")
}
