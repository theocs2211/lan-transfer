package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: No command specified.\n\nUsage:\n   app receive <destination>\n   app send <file1> [file2 ...]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "receive":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing required argument <destination> for 'receive'.\n\nUsage:\n   app receive <destination>")
			os.Exit(1)
		}

		go func() {
			if err := receiveDiscovery(); err != nil {
				fmt.Println("Error: ", err)
				os.Exit(1)
			}
		}()

		err := receive(os.Args[2])
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
	case "send":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing required arguments <file> for 'send'.\n\nUsage:\n   app send <file1> [file2 ...]")
			os.Exit(1)
		}

		devices, err := sendDiscovery()
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}

		ip, err := selectDevice(devices)
		if err != nil {
			fmt.Println("Error: ", err)
		}

		err = sendFiles(ip, os.Args[2:])
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Error: Invalid command specified.\n\nUsage:\n   app receive <destination>\n   app send <file1> [file2 ...]")
		os.Exit(1)
	}
}
