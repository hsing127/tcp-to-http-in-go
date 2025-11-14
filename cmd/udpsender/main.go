package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		return
	}

	dial, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return
	}
	defer dial.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf(">")
		string, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("read error: %v", err)
			continue
		}

		if _, err := dial.Write([]byte(string)); err != nil {
			fmt.Printf("write error %v", err)
		}
	}
}
