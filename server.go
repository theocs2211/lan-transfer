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
	"path/filepath"
	"strings"
)

func receive(dest string) error {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		return err
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		err = processConnection(conn, dest)
		if err != nil {
			fmt.Println("Error: ", err)
		}
	}
}

const protocolName = "LANTRANSFER"

var magicBytes = []byte(protocolName)

func processConnection(conn net.Conn, dest string) error {
	defer func() {
		err := conn.Close()
		if err != nil {
			fmt.Println("Error: ", err)
		}
	}()

	var expectedMagicBytes [11]byte

	_, err := io.ReadFull(conn, expectedMagicBytes[:])
	if err != nil {
		return err
	}

	if !bytes.Equal(magicBytes, expectedMagicBytes[:]) {
		ErrInvalidMagicBytes := errors.New("invalid protocol signature")
		return ErrInvalidMagicBytes
	}
	fmt.Println("Valid LANTRANSFER connection.")

	var JSONSizeBytes [4]byte

	_, err1 := io.ReadFull(conn, JSONSizeBytes[:])
	if err1 != nil {
		return err1
	}

	JSONSize := binary.BigEndian.Uint32(JSONSizeBytes[:])

	fmt.Println("JSON size received: ", JSONSize)

	JSONBytes := make([]byte, JSONSize)

	_, err2 := io.ReadFull(conn, JSONBytes)
	if err2 != nil {
		return err2
	}

	var metadata FileMetadata

	err3 := json.Unmarshal(JSONBytes, &metadata)
	if err3 != nil {
		return err3
	}
	fmt.Println("JSON received successfully: ", metadata)

	ack := byte(0x00)

	err4 := receiveFile(dest, metadata, conn)
	if err4 == nil {
		ack = 0x01
	}

	_, err5 := conn.Write([]byte{ack})
	if err5 != nil {
		return errors.Join(err4, err5)
	}

	return err4
}

func receiveFile(dest string, metadata FileMetadata, conn net.Conn) error {
	var buffer [32768]byte
	var accumulator uint64 = 0

	fileName := filepath.Base(filepath.Clean(metadata.Name))
	filePath := filepath.Join(dest, fileName)

	tempFile, err := os.CreateTemp(dest, "")
	if err != nil {
		return err
	}

	success := false
	defer func() {
		if !success {
			_ = tempFile.Close()

			_ = os.Remove(tempFile.Name())
		}
	}()

	for accumulator < metadata.FileSize {
		var bufferLimit int
		if metadata.FileSize-accumulator < 32768 {
			bufferLimit = int(metadata.FileSize - accumulator)
		} else {
			bufferLimit = 32768
		}

		n, err := conn.Read(buffer[:bufferLimit])
		if err != nil {
			return err
		}

		_, err2 := io.Copy(tempFile, bytes.NewReader(buffer[:n]))
		if err2 != nil {
			return err2
		}

		accumulator += uint64(n)
	}

	err3 := tempFile.Close()
	if err3 != nil {
		return err3
	}

	exists, err4 := fileExists(filePath)
	if err4 != nil {
		return err4
	}

	var finalPath string

	if !exists {
		finalPath = filePath
	} else {
		nextPath, err := nextAvailablePath(filePath)
		if err != nil {
			return err
		}

		finalPath = nextPath
	}

	err = os.Rename(tempFile.Name(), finalPath)
	if err != nil {
		return err
	}

	success = true

	fmt.Println("File received successfully in ", finalPath)
	fmt.Println("")

	return nil
}

func nextAvailablePath(fullPath string) (string, error) {
	_, err := os.Stat(fullPath)
	if errors.Is(err, os.ErrNotExist) {
		return fullPath, nil
	}
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(fullPath)
	ext := filepath.Ext(fullPath)
	base := strings.TrimSuffix(filepath.Base(fullPath), ext)

	for n := 1; ; n++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, n, ext))
		_, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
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
