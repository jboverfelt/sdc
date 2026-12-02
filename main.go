package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"

	"go.bug.st/serial"
)

const CIVAddress = 0x94
const BR = 19200
const SerialPort = "/dev/ic7300"

var preamble = []byte{
	// Constant preamble
	0xFE, 0xFE, CIVAddress, 0xE0,
	// DATA MOD specific values
	0x1A, 0x05, 0x00, 0x67,
}

const end = 0xFD

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: sdc [acc | usb]")
		os.Exit(-1)
	}

	fullCmd, err := genFullCmd(os.Args[1])
	check(err)

	mode := &serial.Mode{
		BaudRate: BR,
		DataBits: 8,
	}

	port, err := serial.Open(SerialPort, mode)
	check(err)
	defer func() {
		_ = port.Close()
	}()

	err = binary.Write(port, binary.BigEndian, fullCmd)
	check(err)
}

func genFullCmd(arg string) ([]byte, error) {
	var cmd byte

	switch arg {
	case "acc":
		cmd = 0x01
	case "usb":
		cmd = 0x03
	default:
		return nil, errors.New("argument must be either 'acc' or 'usb'")
	}

	return append(preamble, cmd, end), nil
}
