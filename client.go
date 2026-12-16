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
)

func send(address, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	fileStat, err2 := file.Stat()
	if err2 != nil {
		return err2
	}

	metadata := FileMetadata{
		Name:     fileStat.Name(),
		FileSize: uint64(fileStat.Size()),
	}

	conn, err3 := net.Dial("tcp", address)
	if err3 != nil {
		return err3
	}
	defer func() {
		_ = conn.Close()
	}()

	_, err4 := io.WriteString(conn, protocolName)
	if err4 != nil {
		return err4
	}

	JSONBytes, err5 := json.Marshal(metadata)
	if err5 != nil {
		return err5
	}

	JSONSize := uint32(len(JSONBytes))
	var JSONSizeBytes [4]byte

	binary.BigEndian.PutUint32(JSONSizeBytes[:], JSONSize)

	_, err6 := io.Copy(conn, bytes.NewReader(JSONSizeBytes[:]))
	if err6 != nil {
		return err6
	}

	_, err7 := io.Copy(conn, bytes.NewReader(JSONBytes))
	if err7 != nil {
		return err7
	}

	fmt.Println("Mensage sent")

	_, err8 := io.Copy(conn, file)
	if err8 != nil {
		return err8
	}

	var ack [1]byte

	_, err9 := conn.Read(ack[:])
	if err9 != nil {
		return err9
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
