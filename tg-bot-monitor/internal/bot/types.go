package bot

type MessageType string

const (
	MessageTypeText  MessageType = "text"
	MessageTypeToken MessageType = "token"
)

type UserContext struct {
	ChatID    int64
	State     string
	Data      map[string]interface{}
	CreatedAt int64
}
