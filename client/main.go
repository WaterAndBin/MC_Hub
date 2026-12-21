package main

import (
	"flag"
	"io"
	"log"
	"net"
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

	// 2. 发 token 认证
	if _, err := conn.Write([]byte(*token + "\n")); err != nil {
		log.Fatalf("send token: %v", err)
	}

	local := CreateConnMC()
	Join2Conn(local, conn)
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
func Join2Conn(local net.Conn, remote net.Conn) {
	log.Printf("进来了嘛？")

	done := make(chan struct{}, 2)
	go func() {
		n, err := io.Copy(local, remote)
		log.Printf("[client] relay→local done n=%d err=%v", n, err)
		done <- struct{}{}
	}()
	go func() {
		n, err := io.Copy(remote, local)
		log.Printf("[client] local→relay done n=%d err=%v", n, err)
		done <- struct{}{}
	}()
	<-done        // 等任一方结束
	local.Close() // 显式关两端，打断另一方
	remote.Close()
	<-done // 等另一方退出，避免 goroutine 泄漏
}
