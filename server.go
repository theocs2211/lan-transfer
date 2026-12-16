package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"strings"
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
	filePath := path.Join(dest, filename)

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

	exists, err4 := fileExists(filePath)
	if err4 != nil {
		fmt.Println("Error: ", err4)
	}

	if !exists {
		err := os.Rename(tempFile.Name(), filePath)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
	} else {
		dir := path.Dir(filePath)
		ext := path.Ext(filePath)
		base := strings.TrimSuffix(path.Base(filePath), ext)

		for n := 1; ; n++ {
			candidate := path.Join(dir, fmt.Sprintf("%s (%d)%s", base, n, ext))

			exists, err := fileExists(candidate)
			if err != nil {
				fmt.Println("Error: ", err)
				return
			}

			if !exists {
				err := os.Rename(tempFile.Name(), candidate)
				if err != nil {
					fmt.Println("Error: ", err)
					return
				}

				break
			}
		}
	}

	success = true

	fmt.Println("File received successfully in ", filePath)
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
