package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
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

	var expectedMagicBytes [11]byte

	_, err := io.ReadFull(conn, expectedMagicBytes[:])
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	if !bytes.Equal(magicBytes, expectedMagicBytes[:]) {
		fmt.Println("Error: Invalid protocol signature.")
		return
	}
	fmt.Println("Valid LANTRANSFER connection.")

	var JSONSizeBytes [4]byte

	_, err1 := io.ReadFull(conn, JSONSizeBytes[:])
	if err1 != nil {
		fmt.Println("Error: ", err1)
		return
	}

	JSONSize := binary.BigEndian.Uint32(JSONSizeBytes[:])

	fmt.Println("JSON size recived: ", JSONSize)

	JSONBytes := make([]byte, JSONSize)

	_, err2 := io.ReadFull(conn, JSONBytes)
	if err2 != nil {
		fmt.Println("Error: ", err2)
		return
	}

	var metadata FileMetadata

	err3 := json.Unmarshal(JSONBytes, &metadata)
	if err3 != nil {
		fmt.Println("Error: ", err3)
		return
	}

	fmt.Println("JSON received successfully: ", metadata)
}
