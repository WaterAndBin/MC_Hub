package message

import "encoding/json"

func BuildWarning(title, content string) string {
	card := map[string]any{
		"schema": "2.0",
		"config": map[string]any{"update_multi": true},
		"header": map[string]any{
			"template": "yellow",
			"title": map[string]any{
				"tag":     "plain_text",
				"content": "⚠️ " + title,
			},
		},
		"body": map[string]any{
			"elements": []any{
				map[string]any{
					"tag":     "markdown",
					"content": content,
				},
			},
		},
	}
	b, _ := json.Marshal(card)
	return string(b)
}
