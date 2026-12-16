package main

import (
	"fmt"
	"net"
	"os"
)

func receive() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}

		data := make([]byte, 10)

		n, err2 := conn.Read(data[:])
		if err2 != nil {
			fmt.Println("Error: ", err2)
			continue
		}

		for i := range n {
			fmt.Print(string(data[i]))
		}
		fmt.Println("")

		err3 := conn.Close()
		if err3 != nil {
			fmt.Println("Error: ", err3)
		}
	}
}
