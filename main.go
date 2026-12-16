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
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing required argument <destination> for 'receive'.\n\nUsage:\n   app receive <destination>")
			os.Exit(1)
		}
		receive(os.Args[2])
	case "send":
		if len(os.Args) < 4 {
			fmt.Println("Error: Missing required arguments <ip> <file path> for 'send'.\n\nUsage:\n   app send <ip> <file path>")
			os.Exit(1)
		}
		send(os.Args[2], os.Args[3])
	default:
		fmt.Println("Error: Invalid command specified.\n\nUsage:\n   app receive\n   app send <ip>")
		os.Exit(1)
	}
}
