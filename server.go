package main

import (
	"bytes"
	"fmt"
	"io"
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

		processConnection(conn)
	}
}

const protocolName = "LANTRANSFER"

var magicBytes = []byte(protocolName)

func processConnection(conn net.Conn) {
	defer func() {
		err := conn.Close()
		if err != nil {
			fmt.Println("Error: ", err)
		}
	}()

	var data [11]byte

	_, err := io.ReadFull(conn, data[:])
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	if !bytes.Equal(magicBytes, data[:]) {
		fmt.Println("Error: Invalid protocol signature.")
		return
	}

	fmt.Println("Valid LANTRANSFER connection.")
}
