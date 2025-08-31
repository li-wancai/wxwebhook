package wechatsend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// Send sends a message to Wechat Webhook
func (c *Client) Send(msg Message) error {
	payload := map[string]interface{}{
		"msgtype": msg.messageType(),
		msg.messageType(): msg,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	resp, err := c.httpClient.Post(c.webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
