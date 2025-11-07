package main
import (
	"fmt"
	"net"
	"io"
	"bytes"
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

		for line := range getLinesChannel(conn){
			fmt.Printf("read: %s\n", line)
		}
	}
	listener.Close()
}
