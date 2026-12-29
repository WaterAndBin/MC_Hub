package main

import (
	connect "MC_Hub/client/server"
	"MC_Hub/config"
	"io"
	"log"
	"os"
	"time"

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

	// 开始连接
	connect.StartConnect()
}
