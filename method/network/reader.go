package network

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
)




func fileCopyHandler(w http.ResponseWriter, r *http.Request) {
	// 1. 古いファイルを読み込む
	f, err := os.OpenFile("old.txt", os.O_RDWR|os.O_CREATE, 0666)

	var buffer bytes.Buffer
	buffer.WriteString("ふるいよ")

	f.Write(buffer.Bytes())
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// 2. 新しいファイルを生成
	nf, err := os.Create("new.txt")
	if err != nil {
		panic(err)
	}
	defer nf.Close()

	// 3. 古いファイルを新しいファイルにコピー
	content, err := os.ReadFile("old.txt")
	fmt.Println(string(content))
	if err != nil {
		panic(err)
	}
	nf.Write(content)

	// io.Copy(os.Stdout, f)
}