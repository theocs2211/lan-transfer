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

func send(address, filePath string) {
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

	file, err3 := os.Open(filePath)
	if err3 != nil {
		fmt.Println("Error: ", err3)
		os.Exit(1)
	}
	defer func() {
		err := file.Close()
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
	}()

	fileStat, err4 := file.Stat()
	if err4 != nil {
		fmt.Println("Error: ", err4)
		os.Exit(1)
	}

	metadata := FileMetadata{
		Name:     fileStat.Name(),
		FileSize: uint64(fileStat.Size()),
	}

	JSONBytes, err5 := json.Marshal(metadata)
	if err5 != nil {
		fmt.Println("Error: ", err5)
		os.Exit(1)
	}

	JSONSize := uint32(len(JSONBytes))
	var JSONSizeBytes [4]byte

	binary.BigEndian.PutUint32(JSONSizeBytes[:], JSONSize)

	_, err6 := io.Copy(conn, bytes.NewReader(JSONSizeBytes[:]))
	if err6 != nil {
		fmt.Println("Error: ", err6)
		os.Exit(1)
	}

	_, err7 := io.Copy(conn, bytes.NewReader(JSONBytes))
	if err7 != nil {
		fmt.Println("Error: ", err7)
		os.Exit(1)
	}

	fmt.Println("Mensage sent")

	_, err8 := io.Copy(conn, file)
	if err8 != nil {
		fmt.Println("Error: ", err8)
		os.Exit(1)
	}
	fmt.Println("File sent")
}
