package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

func sendFiles(ip net.IP, files []string) error {
	addr := &net.TCPAddr{
		IP:   ip,
		Port: 8080,
	}

	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()

	_, err = io.WriteString(conn, protocolName)
	if err != nil {
		return err
	}

	err = binary.Write(conn, binary.BigEndian, uint16(len(files)))
	if err != nil {
		return err
	}

	fileWord := "files"
	if len(files) == 1 {
		fileWord = "file"
	}
	fmt.Println("Sending", len(files), fileWord, "to", ip)

	for i, file := range files {
		fmt.Printf("\n[%d/%d] %s\n", i+1, len(files), filepath.Base(file))

		err := sendFile(conn, file)
		if err != nil {
			return err
		}
	}

	fmt.Println("\nTransfer completed:", len(files), fileWord, "sent successfully.")

	return nil
}

func sendFile(conn net.Conn, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	fileStat, err := file.Stat()
	if err != nil {
		return err
	}

	metadata := FileMetadata{
		Name:     fileStat.Name(),
		FileSize: uint64(fileStat.Size()),
	}

	JSONBytes, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	JSONSize := uint16(len(JSONBytes))

	err = binary.Write(conn, binary.BigEndian, JSONSize)
	if err != nil {
		return err
	}

	_, err = io.Copy(conn, bytes.NewReader(JSONBytes))
	if err != nil {
		return err
	}

	hash := sha256.New()
	progressDisplay := NewProgressDisplay()
	progressWriter := NewProgressWriter(metadata.FileSize, conn, *progressDisplay)

	if metadata.FileSize == 0 {
		progressDisplay.DisplayProgreess(100)
	}

	writers := io.MultiWriter(progressWriter, hash)

	_, err = io.Copy(writers, file)
	if err != nil {
		return err
	}

	_, err = io.Copy(conn, bytes.NewReader(hash.Sum(nil)))
	if err != nil {
		return err
	}

	var ack [1]byte

	_, err = conn.Read(ack[:])
	if err != nil {
		return err
	}

	switch ack[0] {
	case 0x00:
		ErrTransferRejected := errors.New("server failed to receive the file")
		return ErrTransferRejected
	case 0x01:
		fmt.Println("file successfully received by server")
	default:
		ErrInvalidACK := errors.New("invalid acknowledgment code")
		return ErrInvalidACK
	}

	return nil
}
