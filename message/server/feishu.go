package feishu

import (
	"MC_Hub/config"
	card "MC_Hub/message/card"
	"MC_Hub/message/types"
	"log"

	"github.com/imroc/req/v3"
)

type Card struct {
	cardBuilder *card.CardBuilder
}

func NewCard() *Card {
	return &Card{cardBuilder: card.NewCard()}
}

func (c *Card) SetTitle(title string) *Card {
	c.cardBuilder.SetTitle(title)
	return c
}

func (c *Card) SetContent(content string) *Card {
	c.cardBuilder.SetContent(content)
	return c
}

func (c *Card) SendWarning(receiveId string) {
	if !config.Cfg.Message.Feishu.IsSend {
		return
	}
	SendFeishuCardMessage(receiveId, c.cardBuilder.BuildWarning())
}

func (c *Card) SendSuccess(receiveId string) {
	if !config.Cfg.Message.Feishu.IsSend {
		return
	}
	SendFeishuCardMessage(receiveId, c.cardBuilder.BuildSuccess())
}

func getFeishuToken() *string {
	client := req.C()

	var result types.TokenRes

	resp, err := client.R().
		SetBody(types.TokenReq{
			AppId:     config.Cfg.Message.Feishu.AppId,
			AppSecret: config.Cfg.Message.Feishu.AppSecret,
		}).
		SetSuccessResult(&result).
		Post("https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal")

	if err != nil {
		log.Printf("[message] 飞书登录失败")
		return nil
	}

	if result.Code != 0 {
		log.Printf("[message] 飞书登录失败: code=%d msg=%s (http=%d)",
			result.Code, result.Msg, resp.StatusCode)
		return nil
	}

	if result.TenantAccessToken == "" {
		log.Printf("[message] 飞书返回空 token")
		return nil
	}

	return &result.TenantAccessToken
}

func SendFeishuCardMessage(receiveId string, content string) {
	token := getFeishuToken()
	if token == nil {
		return
	}

	client := req.C() // .DevMode()

	var result types.MessageRes
	var errResult types.MessageErrorRes

	resp, err := client.R().
		SetQueryParam("receive_id_type", "chat_id").
		SetBody(types.MessageReq{
			ReceiveId: receiveId,
			MsgType:   "interactive",
			Content:   content,
		}).
		SetHeader("Authorization", "Bearer "+*token).
		SetSuccessResult(&result).
		SetErrorResult(&errResult).
		Post("https://open.feishu.cn/open-apis/im/v1/messages")

	if err != nil {
		log.Printf("[message] 飞书发送信息失败")
		return
	}

	if resp.IsErrorState() {
		log.Printf("[message] 飞书发送消息失败: http=%d code=%d msg=%s log_id=%s",
			resp.StatusCode, errResult.Code, errResult.Msg, errResult.Error.LogId)
		return
	}

	log.Printf("[message] 飞书发送消息成功")
}
