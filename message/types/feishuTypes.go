package types

type TokenReq struct {
	AppId     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
}

type TokenRes struct {
	Code              int    `json:"code"`
	Msg               string `json:"msg"`
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"`
}

type MessageReq struct {
	ReceiveId string `json:"receive_id"`
	MsgType   string `json:"msg_type"`
	Content   string `json:"content"`
}

type MessageRes struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data MessageData `json:"data"`
}

type MessageData struct {
	MessageId      string           `json:"message_id"`
	RootId         string           `json:"root_id"`
	ParentId       string           `json:"parent_id"`
	ThreadId       string           `json:"thread_id"`
	MsgType        string           `json:"msg_type"`
	CreateTime     string           `json:"create_time"`
	UpdateTime     string           `json:"update_time"`
	Deleted        bool             `json:"deleted"`
	Updated        bool             `json:"updated"`
	ChatId         string           `json:"chat_id"`
	Sender         MessageSender    `json:"sender"`
	Body           MessageBody      `json:"body"`
	Mentions       []MessageMention `json:"mentions"`
	UpperMessageId string           `json:"upper_message_id"`
}

type MessageSender struct {
	Id         string `json:"id"`
	IdType     string `json:"id_type"`
	SenderType string `json:"sender_type"`
	TenantKey  string `json:"tenant_key"`
}

type MessageBody struct {
	Content string `json:"content"`
}

type MessageMention struct {
	Key       string `json:"key"`
	Id        string `json:"id"`
	IdType    string `json:"id_type"`
	Name      string `json:"name"`
	TenantKey string `json:"tenant_key"`
}

type MessageErrorRes struct {
	Code  int    `json:"code"`
	Msg   string `json:"msg"`
	Error struct {
		LogId          string `json:"log_id"`
		Troubleshooter string `json:"troubleshooter"`
	} `json:"error"`
}
