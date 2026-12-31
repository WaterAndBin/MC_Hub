package robot

import (
	"MC_Hub/config"
	feishu "MC_Hub/message/server"
)

func FeishuSendWarning(title string, content string) {
	if config.Cfg.Message.Feishu.IsSend {
		feishu.NewCard().SetTitle(title).SetContent(content).SendWarning()
	}
}

func FeishuSendSuccess(title string, content string) {
	if config.Cfg.Message.Feishu.IsSend {
		feishu.NewCard().SetTitle(title).SetContent(content).SendSuccess()
	}
}
