package main

import (
	"fmt"

	// This tells the Go engine we are explicitly using these libraries
	_ "golang.org/x/oauth2/google"
	_ "google.golang.org/api/gmail/v1"
)

func main() {
	fmt.Println("InboxTrigger-GO initialized!")
}

