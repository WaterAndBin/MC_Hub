package robot

import (
	"MC_Hub/config"
	feishu "MC_Hub/message/server"
)

func FeishuSendWarning(receiveId string, title string, content string) {
	if config.Cfg.Message.Feishu.IsSend {
		feishu.NewCard().SetTitle(title).SetContent(content).SendWarning(receiveId)
	}
}

func FeishuSendSuccess(receiveId string, title string, content string) {
	if config.Cfg.Message.Feishu.IsSend {
		feishu.NewCard().SetTitle(title).SetContent(content).SendSuccess(receiveId)
	}
}
