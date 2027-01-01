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
			fmt.Println()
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

	var fileCount uint16
	err = binary.Read(conn, binary.BigEndian, &fileCount)
	if err != nil {
		return err
	}

	fileWord := "files"
	if fileCount == 1 {
		fileWord = "file"
	}
	fmt.Println("Receiving", fileCount, fileWord)

	createdDirs := make(map[string]string)

	for i := 0; i < int(fileCount); i++ {
		var JSONSize uint16
		err = binary.Read(conn, binary.BigEndian, &JSONSize)
		if err != nil {
			return err
		}

		if JSONSize > 4096 {
			ErrJSONTooLarge := errors.New("JSON metadata exceeds maximum allowed size")
			return ErrJSONTooLarge
		}

		JSONBytes := make([]byte, JSONSize)

		_, err = io.ReadFull(conn, JSONBytes)
		if err != nil {
			return err
		}

		var metadata FileMetadata

		err = json.Unmarshal(JSONBytes, &metadata)
		if err != nil {
			return err
		}

		metadata.Name = strings.TrimSpace(metadata.Name)

		ErrInvalidFileName := errors.New("invalid file name")
		switch metadata.Name {
		case "", ".", "..", "\\", "/":
			return ErrInvalidFileName
		}
		if metadata.Name != filepath.Base(metadata.Name) {
			return ErrInvalidFileName
		}
		if !filepath.IsLocal(metadata.Name) {
			return ErrInvalidFileName
		}
		if strings.ContainsAny(metadata.Name, `/\`) {
			return ErrInvalidFileName
		}

		ack := byte(0x00)

		fmt.Printf("\n[%d/%d] %s\n", i+1, fileCount, metadata.Name)

		var fileDest string

		if metadata.RelativePath == "" {
			fileDest = dest
		} else {
			root, remainingPath, _ := strings.Cut(filepath.ToSlash(metadata.RelativePath), "/")
			var newPath string

			if newDir, exists := createdDirs[root]; exists {
				newPath = filepath.Join(dest, newDir)
			} else {
				newPath, err = nextAvailablePath(filepath.Join(dest, root))
				if err != nil {
					return err
				}

				createdDirs[root] = filepath.Base(newPath)
			}

			fileDest = filepath.Join(newPath, remainingPath)
		}
		fmt.Println(fileDest)

		err1 := receiveFile(fileDest, metadata, conn)
		if err1 == nil {
			ack = 0x01
		}

		_, err = conn.Write([]byte{ack})
		if err != nil {
			return errors.Join(err, err1)
		}

		if err1 != nil {
			return err1
		}
	}

	fmt.Println("\nTransfer completed:", fileCount, fileWord, "received successfully.\n\n")

	return nil
}

func receiveFile(dest string, metadata FileMetadata, conn net.Conn) error {
	err := os.MkdirAll(dest, 0o755)
	if err != nil {
		return err
	}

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

	hash := sha256.New()
	var buffer [32768]byte
	var accumulator uint64 = 0

	progressDisplay := NewProgressDisplay()
	progressWriter := NewProgressWriter(metadata.FileSize, tempFile, *progressDisplay)

	if metadata.FileSize == 0 {
		progressDisplay.DisplayProgreess(100)
	}

	for accumulator < metadata.FileSize {
		bufferLimit := min(metadata.FileSize-accumulator, 32768)

		n, err := conn.Read(buffer[:bufferLimit])
		if err != nil {
			return err
		}

		writers := io.MultiWriter(progressWriter, hash)

		_, err2 := io.Copy(writers, bytes.NewReader(buffer[:n]))
		if err2 != nil {
			return err2
		}

		accumulator += uint64(n)
	}

	err3 := tempFile.Close()
	if err3 != nil {
		return err3
	}

	localFileHash := hash.Sum(nil)

	var remoteFileHash [32]byte
	_, err = io.ReadFull(conn, remoteFileHash[:])
	if err != nil {
		return err
	}

	if !bytes.Equal(localFileHash, remoteFileHash[:]) {
		ErrHashMismatch := errors.New("file hash mismatch")
		return ErrHashMismatch
	}

	filePath, err := nextAvailablePath(filepath.Join(dest, metadata.Name))
	if err != nil {
		return err
	}

	err = os.Rename(tempFile.Name(), filePath)
	if err != nil {
		return err
	}

	success = true

	fmt.Println("File received successfully in", filePath)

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
		exists, err := fileExists(candidate)
		if err != nil {
			return "", err
		}

		if !exists {
			return candidate, nil
		}
	}
}

func fileExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
