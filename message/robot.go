package main

import (
	"MC_Hub/config"
	feishu "MC_Hub/message/server"
	"log"
)

func main() {
	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("[message] 加载配置失败: %v", err)
	}

	feishu.SendFeishuMessage("{\"text\":\"test content\"}")
}

func FeishuSend() {
	feishu.SendFeishuMessage("{\"text\":\"test content\"}")
}
