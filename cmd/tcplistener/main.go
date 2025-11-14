package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"proj/internal/request"
)

func getLinesChannel(f io.ReadCloser) <- chan string{
	strChannel := make(chan string)

	go func() {
		defer f.Close()
		defer close(strChannel)

		str := ""

	for {
		data := make([]byte, 8)
		n, err := f.Read(data)
		if err != nil{
			break
		}

		data = data[:n]
		if i := bytes.IndexByte(data, '\n'); i != -1 {
			str += string(data[:i])
			data = data[i + 1:]
			strChannel <- str
			str = ""
		}

		str += string(data)
	}
	if len(str) != 0{
			strChannel <- str
	}
	}()

	return strChannel

}

func main(){
	listener, err := net.Listen("tcp", ":42069")
	if err != nil{
		fmt.Println(err)
	}
	for {
		conn, err := listener.Accept()
		if err != nil{
			fmt.Println(err)
		}

		r, err := request.RequestFromReader(conn)
		if err != nil{
			log.Fatal("error", "error", err)
		}

		fmt.Printf("Request line:\n")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")
		r.Headers.ForEach(func(n, v string){
			fmt.Printf("- %s: %s\n", n, v)
		})
		fmt.Printf("Body:\n")
		fmt.Printf("%s\n", r.Body)
	}
	listener.Close()
}
