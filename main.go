package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: No command specified.\n\nUsage:\n   app receive\n   app send <ip>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "receive":
		receive()
	case "send":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing required argument <ip> for 'send'.\n\nUsage:\n   app send <ip>")
			os.Exit(1)
		}
		send(os.Args[2])
	default:
		fmt.Println("Error: Invalid command specified.\n\nUsage:\n   app receive\n   app send <ip>")
		os.Exit(1)
	}
}
