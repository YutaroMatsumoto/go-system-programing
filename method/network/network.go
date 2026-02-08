package network

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	// "github.com/caarlos0/env/v11"
)

var HTTP = struct {
	Addr      string
	Handler   http.Handler
}{
	Addr:      ":8080",
	Handler:   nil,
}

var server = &http.Server{
	Addr:      HTTP.Addr,
	Handler:   HTTP.Handler,
}


func Network() {
	fmt.Println("start server")

	// writer handler
	http.HandleFunc("/", handler) // 第一引数のpathで、第二引数のhandlerを呼び出す
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/csv", csvFileHandler)

	// reader handler
	http.HandleFunc("/fileCopy", fileCopyHandler)

	
	server.ListenAndServe()
	// http.ListenAndServe(":8080", nil)

	fmt.Println("start server")
	return

	conn, err := net.Dial("tcp", "google.com:80")

	if err != nil {
		panic(err)
	}
	
	conn.Write([]byte("GET / HTTP/1.0\r\n\r\n"))
	io.Copy(os.Stdout, conn)

	req, err := http.NewRequest("GET", "https://example.com", nil)
	req.Write(conn)
	}