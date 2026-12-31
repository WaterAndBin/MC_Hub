package message

import "encoding/json"

type CardBuilder struct {
	title   string
	content string
}

func NewCard() *CardBuilder {
	return &CardBuilder{}
}

func (c *CardBuilder) SetTitle(title string) *CardBuilder {
	c.title = title
	return c
}

func (c *CardBuilder) SetContent(content string) *CardBuilder {
	c.content = content
	return c
}

func (c *CardBuilder) BuildWarning() string {
	return c.build("yellow", "⚠️ "+c.title)
}

func (c *CardBuilder) BuildSuccess() string {
	return c.build("green", "✅ "+c.title)
}

func (c *CardBuilder) build(template string, title string) string {
	card := map[string]any{
		"schema": "2.0",
		"config": map[string]any{"update_multi": true},
		"header": map[string]any{
			"template": template,
			"title": map[string]any{
				"tag":     "plain_text",
				"content": title,
			},
		},
		"body": map[string]any{
			"elements": []any{
				map[string]any{
					"tag":     "markdown",
					"content": c.content,
				},
			},
		},
	}
	b, _ := json.Marshal(card)
	return string(b)
}
