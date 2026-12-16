package main

import (
	"encoding/binary"
	"fmt"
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

	_, err2 := conn.Write([]byte("LANTRANSFER"))
	if err2 != nil {
		fmt.Println("Error: ", err2)
		os.Exit(1)
	}

	var JSONSize uint32 = 0
	var JSONSizeBytes [4]byte

	binary.BigEndian.PutUint32(JSONSizeBytes[:], JSONSize)

	_, err3 := conn.Write(JSONSizeBytes[:])
	if err3 != nil {
		fmt.Println("Error: ", err3)
		os.Exit(1)
	}

	fmt.Println("Mensage sent")
}
