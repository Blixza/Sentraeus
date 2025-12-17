package bot

// MessageType represents the type of a message.
type MessageType string

const (
	// MessageTypeText represents a text message.
	MessageTypeText  MessageType = "text"
	// MessageTypeToken represents a token message.
	MessageTypeToken MessageType = "token"
)

// UserContext represents the context of a user in the bot.
type UserContext struct {
	ChatID    int64
	State     string
	Data      map[string]interface{}
	CreatedAt int64
}
