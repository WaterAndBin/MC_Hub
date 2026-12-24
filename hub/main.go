package main

import (
	"go-test/config"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/yamux"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
)

var (
	tunnelMu sync.Mutex
	session  *yamux.Session
)

func main() {
	// logs/hub/app-2026-12-24.log，每天切一次，保留 30 天
	writer, err := rotatelogs.New(
		"logs/hub/app-%Y-%m-%d.log",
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
		log.Fatalf("[hub] 加载配置失败: %v", err)
	}

	log.Printf("[hub] 隧道端口=%s 对外端口=%s", config.Cfg.Hub.TunnelAddr, config.Cfg.Hub.PublicAddr)

	// 监听控制端口（等内网客户端）
	clientLan, err := net.Listen("tcp", config.Cfg.Hub.TunnelAddr)
	if err != nil {
		log.Fatalf("listen ctrl: %v", err)
	}

	// 监听对外端口（等玩家）
	player, err := net.Listen("tcp", config.Cfg.Hub.PublicAddr)
	if err != nil {
		log.Fatalf("listen public: %v", err)
	}

	go acceptTunnel(clientLan)
	acceptPlayer(player)
}

// 接受内网客户端连接，做认证后登记为隧道
func acceptTunnel(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[hub] 与内网客户端建立失败: %v", err)
			continue
		}
		go handleTunnel(conn)
	}
}

func handleTunnel(conn net.Conn) {
	// 认证：客户端第一行发 token
	// buf := make([]byte, 64)
	// n, err := conn.Read(buf)
	// if err != nil {
	// 	log.Printf("[hub] read token err: %v", err)
	// 	conn.Close()
	// 	return
	// }
	// got := string(buf[:n])
	// // 去掉换行
	// for len(got) > 0 && (got[len(got)-1] == '\n' || got[len(got)-1] == '\r') {
	// 	got = got[:len(got)-1]
	// }
	// if got != *token {
	// 	log.Printf("[hub] bad token from %s (len=%d)", conn.RemoteAddr(), len(got))
	// 	conn.Close()
	// 	return
	// }

	// 建立 yamux session
	tunnelMu.Lock()
	sessClient, err := yamux.Client(conn, nil)
	if err != nil {
		log.Printf("[hub] 建立 yamux session 失败: %v", err)
		conn.Close()
		tunnelMu.Unlock()
		return
	}
	if session != nil {
		session.Close()
	}
	session = sessClient
	tunnelMu.Unlock()
	log.Printf("[hub] 隧道注册成功 (yamux session) %s", conn.RemoteAddr())

	// 隧道关闭
	<-sessClient.CloseChan()

	log.Printf("[hub] 隧道断开连接 %s", conn.RemoteAddr())
	tunnelMu.Lock()
	if session == sessClient { // 清自己的隧道
		session = nil
	}
	tunnelMu.Unlock()
}

// 接受玩家连接，转发到隧道
func acceptPlayer(player net.Listener) {
	for {
		conn, err := player.Accept()

		if err != nil {
			log.Printf("[hub] 玩家连接错误err: %v", err)
			continue
		}

		go handlePlayer(conn)
	}
}

// 处理玩家数据情况
func handlePlayer(player net.Conn) {
	tunnelMu.Lock()
	t := session
	tunnelMu.Unlock()

	if t == nil {
		log.Printf("[hub] 暂无可用隧道,玩家IP: %s", player.RemoteAddr())
		player.Close()
		return
	}

	stream, err := t.OpenStream()
	if err != nil {
		log.Printf("[hub] 打开隧道流失败: %v", err)
		player.Close()
		return
	}
	log.Printf("[hub] 接入隧道: 玩家IP: %s <-> 隧道IP: %s", player.RemoteAddr(), t.RemoteAddr())

	// 双向转发
	done := make(chan struct{}, 2)
	go func() {
		io.Copy(stream, player)
		done <- struct{}{}
	}()
	go func() {
		io.Copy(player, stream)
		done <- struct{}{}
	}()

	<-done
	stream.Close()
	player.Close()

	<-done
	log.Printf("[hub] 玩家已断开连接,玩家IP: %s", player.RemoteAddr())
}
