package main

import (
	"MC_Hub/config"
	connect "MC_Hub/hub/server"
	"io"
	"log"
	"os"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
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

	connect.StartConnect()
}
