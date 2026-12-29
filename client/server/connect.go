package connect

import (
	"MC_Hub/config"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/hashicorp/yamux"
)

func StartConnect() {
	// 建立连接
	hub := CreateConnHub()

	// 发 token 认证
	if _, err := hub.Write([]byte(config.Cfg.Client.Token + "\n")); err != nil {
		log.Fatalf("[客户端] 发送 token 失败: %v", err)
	}

	// 等 hub 确认（hub 认证通过后回一个字节，client 再建 yamux）
	// 这样能确保 token 不会和 yamux 数据混在一起
	ack := make([]byte, 1)
	hub.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(hub, ack); err != nil {
		log.Fatalf("[客户端] 等待认证确认失败: %v", err)
	}
	hub.SetReadDeadline(time.Time{})

	log.Printf("[客户端] 认证通过，开始建立 yamux 会话")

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
	cert, err := os.ReadFile(config.Cfg.Client.TLSCert)
	// 读取证书
	if err == nil {
		// 创建一个空的证书池
		certPool := x509.NewCertPool()
		// 看是否能解析出证书
		if certPool.AppendCertsFromPEM(cert) {
			host, _, err := net.SplitHostPort(config.Cfg.Client.HubAddr)

			if err != nil {
				log.Fatalf("[客户端] 解析 HubAddr 失败: %v", err)
			}

			conn, err := tls.Dial("tcp", config.Cfg.Client.HubAddr, &tls.Config{
				RootCAs:    certPool,
				ServerName: host,
				MinVersion: tls.VersionTLS12,
			})

			if err == nil {
				log.Printf("[客户端] 与中转站建立连接成功(TLS) %v", conn.RemoteAddr())
				return conn
			}

			log.Fatalf("[客户端] TLS 连接失败，回退明文: %v", err)
		}
	}

	log.Fatalf("[客户端] 加载 TLS 证书失败，无法建立连接 %v", err)

	return nil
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
