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

func send(address string) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}
	defer func() {
		err := conn.Close()
		if err != nil {
			fmt.Println("Error: ", err)
		}
	}()

	_, err2 := io.WriteString(conn, protocolName)
	if err2 != nil {
		fmt.Println("Error: ", err2)
		os.Exit(1)
	}

	metadata := FileMetadata{
		Name:     "Test",
		FileSize: 64,
	}

	JSONBytes, err3 := json.Marshal(metadata)
	if err3 != nil {
		fmt.Println("Error: ", err3)
		os.Exit(1)
	}

	JSONSize := uint32(len(JSONBytes))
	var JSONSizeBytes [4]byte

	binary.BigEndian.PutUint32(JSONSizeBytes[:], JSONSize)

	_, err4 := io.Copy(conn, bytes.NewReader(JSONSizeBytes[:]))
	if err4 != nil {
		fmt.Println("Error: ", err4)
		os.Exit(1)
	}

	_, err5 := io.Copy(conn, bytes.NewReader(JSONBytes))
	if err5 != nil {
		fmt.Println("Error: ", err5)
		os.Exit(1)
	}

	fmt.Println("Mensage sent")
}
