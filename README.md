# wxwebhook

wxwebhook是一个Go语言库，用于发送企业微信Webhook消息。支持多种消息类型，包括文本、markdown、图片、新闻和文件。
官方配置说明请参考[企业微信文档](https://work.weixin.qq.com/api/doc/90000/90136/91770)。

## 安装

```bash
go get github.com/li-wancai/wxwebhook
```

## 快速开始

### 发送文本消息

```go
package main

import (
	"log"

	"github.com/li-wancai/wxwebhook/pkg/wechatsend"
)

func main() {
	client := wechatsend.NewClient("your-webhook-key")
	
	msg := wechatsend.TextMessage{
		Content:   "Hello from wxwebhook!",
		Mentioned: []string{"@all"},
	}
	
	if err := client.Send(msg); err != nil {
		log.Fatal(err)
	}
}
```

### 发送Markdown消息

```go
msg := wechatsend.MarkdownMessage{
	Content: `实时新增用户反馈<font color="warning">132例</font>，请相关同事注意。
>类型:<font color="comment">用户反馈</font>
>普通用户反馈:<font color="comment">117例</font>
>VIP用户反馈:<font color="comment">15例</font>`,
}
```

### 上传并发送文件

```go
mediaID, err := client.UploadMedia("your-webhook-key", "path/to/file", "file")
if err != nil {
	log.Fatal(err)
}

fileMsg := wechatsend.FileMessage{
	MediaID: mediaID,
}

if err := client.Send(fileMsg); err != nil {
	log.Fatal(err)
}
```

## API文档

### Client

```go
type Client struct {
	webhookURL string
	httpClient *http.Client
}
```

#### NewClient

```go
func NewClient(webhookKey string) *Client
```

创建一个新的Webhook客户端。

#### Send

```go
func (c *Client) Send(msg Message) error
```

发送消息到企业微信Webhook。

#### UploadMedia

```go
func (c *Client) UploadMedia(webhookKey, filePath, fileType string) (string, error)
```

上传文件到企业微信并返回media_id。

### 消息类型

#### TextMessage

```go
type TextMessage struct {
	Content   string   `json:"content"`
	Mentioned []string `json:"mentioned_list,omitempty"`
	Mobiles   []string `json:"mentioned_mobile_list,omitempty"`
}
```

#### MarkdownMessage

```go
type MarkdownMessage struct {
	Content string `json:"content"`
}
```

#### MarkdownV2Message

```go
type MarkdownV2Message struct {
	Content string `json:"content"`
}
```

#### ImageMessage

```go
type ImageMessage struct {
	Base64  string `json:"base64"`
	MD5Hash string `json:"md5"`
}
```

#### NewsMessage

```go
type NewsMessage struct {
	Articles []Article `json:"articles"`
}

type Article struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	PicURL      string `json:"picurl"`
}
```

#### FileMessage

```go
type FileMessage struct {
	MediaID string `json:"media_id"`
}
```

## 示例

更多示例请查看[examples](examples/)目录。

## 贡献

欢迎提交issue和pull request。

 

 
