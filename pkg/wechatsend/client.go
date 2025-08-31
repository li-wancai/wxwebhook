package wechatsend

import (
	"fmt"
	"net/http"
)

// Client represents a Wechat Webhook client
type Client struct {
	webhookURL string
	httpClient *http.Client
}

// NewClient creates a new Wechat Webhook client
func NewClient(webhookKey string) *Client {
	webhookURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=%s", webhookKey)
	return &Client{
		webhookURL: webhookURL,
		httpClient: &http.Client{},
	}
}
