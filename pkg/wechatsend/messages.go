package wechatsend

// Message represents a base message interface
type Message interface {
	messageType() string
}

// TextMessage represents a text message
type TextMessage struct {
	Content   string   `json:"content"`
	Mentioned []string `json:"mentioned_list,omitempty"`
	Mobiles   []string `json:"mentioned_mobile_list,omitempty"`
}

func (m TextMessage) messageType() string {
	return "text"
}

// MarkdownMessage represents a markdown message
type MarkdownMessage struct {
	Content string `json:"content"`
}

func (m MarkdownMessage) messageType() string {
	return "markdown"
}

// MarkdownV2Message represents a markdown v2 message
type MarkdownV2Message struct {
	Content string `json:"content"`
}

func (m MarkdownV2Message) messageType() string {
	return "markdown_v2"
}

// ImageMessage represents an image message
type ImageMessage struct {
	Base64  string `json:"base64"`
	MD5Hash string `json:"md5"`
}

func (m ImageMessage) messageType() string {
	return "image"
}

// NewsMessage represents a news message
type NewsMessage struct {
	Articles []Article `json:"articles"`
}

type Article struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	PicURL      string `json:"picurl"`
}

func (m NewsMessage) messageType() string {
	return "news"
}

// FileMessage represents a file message
type FileMessage struct {
	MediaID string `json:"media_id"`
}

func (m FileMessage) messageType() string {
	return "file"
}
