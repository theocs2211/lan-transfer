package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
)

func selectDevice(devices []net.IP) (net.IP, error) {
	fmt.Println("Devices found:\n")

	fmt.Println("[0] Enter address manually\n")

	for i, ip := range devices {
		fmt.Printf("[%d] %s\n", i+1, ip.String())
	}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("\nSelect a device: ")
	defer fmt.Print("\033[2J\033[H")

	errFailedToReadInput := errors.New("failed to read user input")
	if scanner.Scan() {
		input := scanner.Text()

		value, err := strconv.Atoi(input)
		if err != nil {
			return nil, err
		}

		if value > len(devices) || value < 0 {
			errInvalidSelection := errors.New("invalid selection")
			return nil, errInvalidSelection
		}

		if value == 0 {
			fmt.Print("Enter IP address: ")

			if !scanner.Scan() {
				return nil, errFailedToReadInput
			}

			input := scanner.Text()

			ip := net.ParseIP(input)
			if ip == nil || ip.To4() == nil {
				errInvalidIP := errors.New("invalid IP address")
				return nil, errInvalidIP
			}

			return ip.To4(), nil
		} else {
			return devices[value-1], nil
		}
	} else {
		return nil, errFailedToReadInput
	}
}
