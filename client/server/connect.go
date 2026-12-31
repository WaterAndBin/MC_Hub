package connect

import (
	"MC_Hub/config"
	robot "MC_Hub/message"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/hashicorp/yamux"
	"github.com/patrickmn/go-cache"
)

var warningCache = cache.New(15*time.Minute, time.Minute)

func StartConnect() {
	reconnect := config.Cfg.Client.ReconnectInterval

	if reconnect <= 0 {
		reconnect = 5
		log.Printf("[客户端] 重连间隔设置小于或等于0秒，已重新设置为5秒")
	}

	log.Printf("[客户端] 重连间隔设置时间为 %d 秒", reconnect)

	for {
		if err := CreateConnect(); err != nil {
			log.Printf("[客户端] 连接断开，%d 秒后重连: %v", reconnect, err)

			// 读取缓存，发送通知
			if _, found := warningCache.Get("client:disconnect"); !found {
				warningCache.Set("client:disconnect", true, cache.DefaultExpiration)
				robot.FeishuSendWarning(config.Cfg.Hub.Message.Feishu.ReceiveId, "客户端断开！", err.Error()+"\n15分钟后重新发送通知")
			}

			time.Sleep(time.Duration(reconnect) * time.Second)
			continue
		}
	}
}

func CreateConnect() error {
	// 建立连接
	hub, err := CreateConnHub()

	if err != nil {
		return fmt.Errorf("建立连接失败: %v", err)
	}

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

	if _, found := warningCache.Get("client:disconnect"); found {
		warningCache.Delete("client:disconnect")
		robot.FeishuSendSuccess(config.Cfg.Hub.Message.Feishu.ReceiveId, "客户端已重新连接！", "客户端重连成功")
	}

	// 设置客户端的 Yamux 会话
	session, err := yamux.Server(hub, nil)
	if err != nil {
		log.Fatalf("[客户端] 建立客户端会话失败 %v", err)
	}

	for {
		stream, err := session.AcceptStream()
		if err != nil {
			return fmt.Errorf("接收服务端连接错误: %v", err)
		}

		go Join2Conn(stream)
	}
}

// 与中转站建立连接
func CreateConnHub() (net.Conn, error) {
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
				return conn, nil
			}

			return nil, fmt.Errorf("TLS 连接失败 %v", err)
		}
	}

	return nil, fmt.Errorf("加载 TLS 证书失败，无法建立连接: %v", err)
}

// 连接本地MC服务器
func CreateConnMC(stream *yamux.Stream) net.Conn {
	local, err := net.Dial("tcp", config.Cfg.Client.TargetMC)

	if err != nil {
		stream.Close()
		log.Fatalf("[客户端] 连接本地MC服务器错误 %v", err)
	}

	log.Printf("[客户端] 连接本地MC服务器成功 %v", local.RemoteAddr())
	return local
}

// 建立连接
func Join2Conn(stream *yamux.Stream) {
	defer stream.Close()

	local := CreateConnMC(stream)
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
