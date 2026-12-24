package main

import (
	"go-test/config"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/hashicorp/yamux"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
)

func main() {
	// logs/client/app-2026-12-24.log，每天切一次，保留 30 天
	writer, err := rotatelogs.New(
		"logs/client/app-%Y-%m-%d.log",
		rotatelogs.WithRotationTime(24*time.Hour),
		rotatelogs.WithMaxAge(30*24*time.Hour),
	)

	if err != nil {
		log.Fatal(err)
	}
	defer writer.Close()

	// 同时写进终端和日志当中
	log.SetOutput(io.MultiWriter(os.Stdout, writer))

	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("[客户端] 加载配置失败: %v", err)
	}

	log.Printf("[客户端] 连接中转站=%s 目标地址=%s", config.Cfg.Client.HubAddr, config.Cfg.Client.TargetMC)

	// 建立连接
	hub := CreateConnHub()

	// 发 token 认证
	// if _, err := conn.Write([]byte(*token + "\n")); err != nil {
	// 	log.Fatalf("send token: %v", err)
	// }

	// 设置客户端的 Yamux 会话
	session, err := yamux.Server(hub, nil)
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

// 与中转站建立连接
func CreateConnHub() net.Conn {
	tcpListener, err := net.Dial("tcp", config.Cfg.Client.HubAddr)

	if err != nil {
		log.Fatalf("[客户端] 与中转站建立连接错误 %v", err)
	}

	log.Printf("[客户端] 与中转站建立连接成功 %v", tcpListener.RemoteAddr())
	return tcpListener
}

// 连接本地MC服务器
func CreateConnMC() net.Conn {
	local, err := net.Dial("tcp", config.Cfg.Client.TargetMC)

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
