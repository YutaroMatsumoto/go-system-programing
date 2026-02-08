package main

import (
	"bytes"
	"fmt"
	"go-system-programming/method/network"
	"strings"

	// "io"
	"os"
)

// func main() {
// 	fmt.Println("Hello, World!")
// }

// TalkというメソッドはTalkerインターフェースを満たすオブジェクトになる
type Talker interface {
	Talk()
	// Talk() string
	// Listen()
}

type Greeter struct {
	name string
}

// Generater型の構造体はTalkメソッドを持つので、Talkerインターフェースを満たす
func (g Greeter) Talk() {
	fmt.Printf("Hello, my name is %s\n", g.name)
}

func (g Greeter) Talker() {
	fmt.Printf("Hello, my name is %s\n", g.name)
}

func (g Greeter) Listen() {
	fmt.Println("Listening...")
}

func main() {
	// ------------------------------
	// ネットワーク通信
	// ------------------------------
	network.Network()

	return

	fmt.Println("Hello, World!")

	var buffer bytes.Buffer
	buffer.Write([]byte("Hello, World!\nbuffer.Bytes()だよ"))
	buffer.WriteString("appendBuffer.WriteString()だよ")

	var builder strings.Builder
	builder.Write([]byte("builder.WriteString()だよ"))

	file, err := os.Create("test.txt")
	if err != nil {
		panic(err)
	}

	// string型をbyte sliceに変換する処理はGo言語のコンパイラに組み込まれている
	// ASCII コード（正確にはUTF-8のバイト値） [72 101 108 108 111 44 32 87 111 114 108 100 33]
	// Go言語でバイトスライスを fmt.Println で出力すると、各バイトの10進数値がこのように表示される
	argByte := []byte("Hello, World!")
	file.Write(buffer.Bytes()) // file.Write(buffer.Bytes())
	file.Close()

	fmt.Println("buffer", buffer)
	fmt.Println("buffer.Bytes()", buffer.Bytes())
	fmt.Println("argByte", argByte)
	fmt.Println(string([]byte{72, 101, 108, 108, 111, 44, 32, 87, 111, 114, 108, 100, 33}))
	fmt.Println("string(argByte)", string(argByte))
	fmt.Println("------------------------")
	

	// ------------------------
	// 変数の型の宣言。これをしないと、talkerはGreeter型のオブジェクトになる
	// var talker Talker

	// GreeterはTalkmethodをもつオブジェクトなので、Talker型の変数に代入できる
	talker := Greeter{"John"}
	// talker = Greeter{"John"}
	talker.Talk()
	// interfaceTest(talker)


	
}


// func interfaceTest(talker Talker) {
// 	fmt.Println("aiue")
// }