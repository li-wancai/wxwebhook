package main

import (
	"fmt"
	"log"

	"github.com/li-wancai/wxwebhook/pkg/wechatsend"
)

func main() {
	// Initialize client with your webhook key
	webhookkey := "your-webhook-key"
	client := wechatsend.NewClient(webhookkey)
	// Send text message
	textMsg := wechatsend.TextMessage{
		Content:   "Hello from wxwebhook!",
		Mentioned: []string{"@all"},
	}
	if err := client.Send(textMsg); err != nil {
		log.Printf("Failed to send text message: %v", err)
	}

	// Send markdown message
	markdownMsg := wechatsend.MarkdownMessage{
		Content: `实时新增用户反馈<font color="warning">132例</font>，请相关同事注意。
			>类型:<font color="comment">用户反馈</font>
			>普通用户反馈:<font color="comment">117例</font>
			>VIP用户反馈:<font color="comment">15例</font>`,
	}
	if err := client.Send(markdownMsg); err != nil {
		log.Printf("Failed to send markdown message: %v", err)
	}

	// Send markdown v2 message
	markdownV2Msg := wechatsend.MarkdownV2Message{
		Content: `# 标题
**加粗** *斜体*
[链接](https://work.weixin.qq.com)
> 引用内容
代码`,
	}
	if err := client.Send(markdownV2Msg); err != nil {
		log.Printf("Failed to send markdown v2 message: %v", err)
	}

	// Send image message (example with placeholder base64)
	imageMsg := wechatsend.ImageMessage{
		Base64:  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z/C/HgAGgwJ/lK3Q6wAAAABJRU5ErkJggg==",
		MD5Hash: "1a2b3c4d5e6f7g8h9i0j",
	}
	if err := client.Send(imageMsg); err != nil {
		log.Printf("Failed to send image message: %v", err)
	}

	// Send news message
	newsMsg := wechatsend.NewsMessage{
		Articles: []wechatsend.Article{
			{
				Title:       "标题",
				Description: "描述",
				URL:         "https://work.weixin.qq.com",
				PicURL:      "http://res.mail.qq.com/node/ww/wwopenmng/images/independent/doc/test_pic_msg.png",
			},
		},
	}
	if err := client.Send(newsMsg); err != nil {
		log.Printf("Failed to send news message: %v", err)
	}

	// Upload and send file
	mediaID, err := client.UploadMedia(webhookkey, "main.go", "file")
	if err != nil {
		log.Printf("Failed to upload file: %v", err)
	} else {
		fmt.Printf("Uploaded file media ID: %s\n", mediaID)
		fileMsg := wechatsend.FileMessage{
			MediaID: mediaID,
		}
		if err := client.Send(fileMsg); err != nil {
			log.Printf("Failed to send file message: %v", err)
		}
	}
}
