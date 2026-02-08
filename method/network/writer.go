package network

import (
	"bytes"

	// "compress/gzip"
	"encoding/csv"

	// "errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
)

// http responseも io.Writerインターフェースを満たすので、io.WriteStringで書き込める
func handler(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, "http.Response Writer sample")
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	var buffer bytes.Buffer
	buffer.WriteString("appendBuffer.WriteString()だよ")
	io.WriteString(w, buffer.String())
}

// fileに書き込んだ内容をhttp responseとして返す
func fileHandler(w http.ResponseWriter, r *http.Request) {
	file, err := os.Create("fileHandler.txt")
	// os.WriteFile()
	// err = errors.New("occurred error")
	
	if err != nil {
		http.Error(w, "Failed to create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() {
		file.Close()
		fmt.Println("file closed")
	}()

	writers := io.MultiWriter(w, file)
	fmt.Fprintf(writers, "fileHandler %s", "aiueo")
	
	// io.WriteString(writers, "fileHandler")
}

func csvFileHandler(w http.ResponseWriter, r *http.Request) {
	// ダウンロード用のヘッダーを設定
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=\"csvFileHandler.csv\"")

	csvFile, err := os.Create("csvFileHandler.csv")
	if err != nil {
		http.Error(w, "Failed to create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer csvFile.Close()

	// writer := gzip.NewWriter(csvFile)
	// writer.Header.Name = "csvFileHandlercsv.csv"
	// defer writer.Close()

	csvWriter := csv.NewWriter(csvFile)
	writers := io.MultiWriter(w, csvFile)
	fmt.Fprintf(writers, "csvFileHandler %s", "aiueo")
	io.WriteString(w, "あいうえお")
	// csvWriter.Write([]string{"csvFileHandler", "aiueo"})
	csvWriter.Flush()
	
	// fmt.Fprintf(csvFile, "csvFileHandler %s", "aiueo")
}

func Writer() {
	fmt.Println("start server")
	http.HandleFunc("/", handler) // 第一引数のpathで、第二引数のhandlerを呼び出す
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/csv", csvFileHandler)
	http.ListenAndServe(":8080", nil)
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