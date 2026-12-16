package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path"
)

func receive(dest string) {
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

		processConnection(conn, dest)
	}
}

const protocolName = "LANTRANSFER"

var magicBytes = []byte(protocolName)

func processConnection(conn net.Conn, dest string) {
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

	fmt.Println("JSON size received: ", JSONSize)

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

	receiveFile(dest, metadata, conn)
}

func receiveFile(dest string, metadata FileMetadata, conn net.Conn) {
	var buffer [32768]byte
	var accumulator uint64 = 0

	filename := path.Base(path.Clean(metadata.Name))
	filepath := path.Join(dest, filename)

	tempFile, err := os.CreateTemp(dest, "")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	success := false
	defer func() {
		if !success {
			err := tempFile.Close()
			if err != nil {
				fmt.Println("Error: ", err)
				return
			}

			err2 := os.Remove(tempFile.Name())
			if err2 != nil {
				fmt.Println("Error: ", err2)
			}
		}
	}()

	for accumulator < metadata.FileSize {
		n, err := conn.Read(buffer[:])
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}

		_, err2 := io.Copy(tempFile, bytes.NewReader(buffer[:n]))
		if err2 != nil {
			fmt.Println("Error: ", err2)
			return
		}

		accumulator += uint64(n)
	}

	err3 := tempFile.Close()
	if err3 != nil {
		fmt.Println("Error: ", err3)
		return
	}

	err2 := os.Rename(tempFile.Name(), filepath)
	if err2 != nil {
		fmt.Println("Error: ", err2)
		return
	}

	success = true

	fmt.Println("File received successfully in ", filepath)
}
