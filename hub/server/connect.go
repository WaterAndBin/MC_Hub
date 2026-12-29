package connect

import (
	"MC_Hub/config"
	"bufio"
	"crypto/subtle"
	"crypto/tls"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/yamux"
)

var (
	tunnelMu sync.Mutex
	session  *yamux.Session
)

func StartConnect() {
	cert, err := tls.LoadX509KeyPair(config.Cfg.Hub.TLSCert, config.Cfg.Hub.TLSKey)
	if err != nil {
		log.Fatalf("[hub] 加载 TLS 证书失败: %v", err)
	}

	// 监听控制端口（等内网客户端）
	clientLan, err := tls.Listen("tcp", config.Cfg.Hub.TunnelAddr, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})

	if err != nil {
		log.Fatalf("[hub] 监听隧道端口（内网客户端）失败: %v", err)
	}

	// 监听对外端口（等玩家）
	player, err := net.Listen("tcp", config.Cfg.Hub.PublicAddr)

	if err != nil {
		log.Fatalf("[hub] 监听对外端口（玩家）失败: %v", err)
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
	// 设置读超时，防慢速攻击/挂起
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("[hub] 读取 token 失败: %v", err)
		conn.Close()
		return
	}
	got := strings.TrimSpace(line)

	// 常量时间比较，防时序攻击
	if subtle.ConstantTimeCompare([]byte(got), []byte(config.Cfg.Hub.Token)) != 1 {
		log.Printf("[hub] token 校验失败, remote=%s", conn.RemoteAddr())
		conn.Close()
		return
	}

	// 认证通过，清除读超时，再建 yamux
	conn.SetReadDeadline(time.Time{})

	// 回一个字节告诉 client 认证通过
	if _, err := conn.Write([]byte{1}); err != nil {
		log.Printf("[hub] 发送认证确认失败: %v", err)
		conn.Close()
		return
	}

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
