package main

import (
	"flag"
	"io"
	"log"
	"net"

	"github.com/hashicorp/yamux"
)

var (
	relayAddr = flag.String("relay", "127.0.0.1:7001", "relay 控制端口地址")
	token     = flag.String("token", "test-token", "认证 token")
	target    = flag.String("target", "127.0.0.1:25565", "本地 MC 服务地址")
)

func main() {
	flag.Parse()
	log.Printf("[客户端] 当前客户地址=%s 目标地址=%s", *relayAddr, *target)

	// 建立连接
	conn := CreateConnVPS()

	// 发 token 认证
	// if _, err := conn.Write([]byte(*token + "\n")); err != nil {
	// 	log.Fatalf("send token: %v", err)
	// }

	// 设置客户端的 Yamux 会话
	session, err := yamux.Server(conn, nil)
	if err != nil {
		log.Fatalf("[客户端] 建立客户端会话失败 %v", err)
	}

	for {
		stream, err := session.AcceptStream()
		if err != nil {
			log.Fatalf("[客户端] 接收服务端连接错误 %v", err)
			return
		}

		go Join2Conn(stream)
	}
}

// 与服务端建立连接
func CreateConnVPS() net.Conn {
	tcpListener, err := net.Dial("tcp", *relayAddr)

	if err != nil {
		log.Fatalf("[客户端] 与服务端建立连接错误 %v", err)
	}

	log.Printf("[客户端] 与服务端建立连接成功 %v", tcpListener.RemoteAddr())
	return tcpListener
}

// 连接本地MC服务器
func CreateConnMC() net.Conn {
	local, err := net.Dial("tcp", *target)

	if err != nil {
		log.Fatalf("[客户端] 连接本地MC服务器错误 %v", err)
	}

	log.Printf("[客户端] 连接本地MC服务器成功 %v", local.RemoteAddr())
	return local
}

// 建立连接
func Join2Conn(stream *yamux.Stream) {
	defer stream.Close()

	local := CreateConnMC()
	defer local.Close()

	done := make(chan struct{}, 2)

	go func() {
		n, err := io.Copy(local, stream)
		log.Printf("[client] 客户端连接用户断开连接：n=%d err=%v", n, err)
		done <- struct{}{}
	}()

	go func() {
		n, err := io.Copy(stream, local)
		log.Printf("[client] 用户连接客户端断开连接：n=%d err=%v", n, err)
		done <- struct{}{}
	}()

	<-done
	stream.Close()

	<-done
	log.Printf("[client] 客户端已断开连接")
}
