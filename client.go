package main

import (
	"fmt"
	"net"
	"os"
)

func send(address string) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}

	_, err2 := conn.Write([]byte("LANTRANSFER"))
	if err2 != nil {
		fmt.Println("Error: ", err2)
		os.Exit(1)
	}

	fmt.Println("Mensage sent")

	err3 := conn.Close()
	if err3 != nil {
		fmt.Println("Error: ", err3)
		os.Exit(1)
	}
}
