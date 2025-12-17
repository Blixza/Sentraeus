package kafka

import (
	"context"
	"encoding/json"
	"strings"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"

	"go.uber.org/zap"
)

func (c *Consumer) processMessage(data []byte) {
	ctx := context.Background()
	log := logger.LoggerFromContext(ctx)

	log.Debug("Processing Kafka message",
		zap.String("data", string(data)),
		zap.Int("length", len(data)),
	)

	var msg domain.KafkaMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Error("Failed to parse Kafka message",
			zap.Error(err),
			zap.String("data", string(data)),
		)
		return
	}

	log.Info("✅ Successfully parsed Kafka message",
		zap.String("service_url", msg.ServiceURL),
		zap.String("message", msg.Message),
		zap.Time("timestamp", msg.Timestamp),
	)

	if msg.ServiceURL != "" {
		c.findAndNotifyUsers(ctx, msg.ServiceURL, msg.Message)
		return
	}

	c.searchAndNotifyUsers(ctx, string(data), msg.Message)
}

func (c *Consumer) findAndNotifyUsers(ctx context.Context, serviceURL, message string) {
	log := logger.LoggerFromContext(ctx)

	log.Info("🔍 Looking for users with service",
		zap.String("url", serviceURL),
		zap.String("message_preview", truncateString(message, 50)),
	)

	if c.handler == nil {
		log.Error("❌ Handler is nil, cannot find users or send notifications")
		return
	}

	chatIDs, err := c.handler.FindUsersByService(ctx, serviceURL)
	if err != nil {
		log.Error("Failed to find users by service",
			zap.String("service_url", serviceURL),
			zap.Error(err),
		)
		return
	}

	if len(chatIDs) == 0 {
		log.Info("ℹ️ No users found for service",
			zap.String("service_url", serviceURL),
		)

		c.checkDatabaseForService(ctx, serviceURL, message)
		return
	}

	log.Info("✅ Found users for service",
		zap.String("service_url", serviceURL),
		zap.Int("user_count", len(chatIDs)),
		zap.Any("user_ids", chatIDs),
	)

	for _, chatID := range chatIDs {
		log.Info("📨 Sending notification to user",
			zap.Int64("chat_id", chatID),
			zap.String("service", serviceURL),
		)

		c.handler.NotifyUser(ctx, chatID, serviceURL, message)
		log.Info("✅ Notification sent",
			zap.Int64("chat_id", chatID),
		)
	}
}

// Заглушка
func (c *Consumer) checkDatabaseForService(ctx context.Context, serviceURL, message string) {
	log := logger.LoggerFromContext(ctx)

	log.Debug("Checking database for service (if repository available)",
		zap.String("service_url", serviceURL),
	)
}

func (c *Consumer) searchAndNotifyUsers(ctx context.Context, rawMessage, parsedMessage string) {
	log := logger.LoggerFromContext(ctx)

	log.Debug("Searching for URLs in raw message",
		zap.String("raw_message_preview", truncateString(rawMessage, 100)),
	)

	words := strings.Fields(rawMessage)

	urlsFound := 0
	
	for _, word := range words {
		if isURL(word) {
			urlsFound++
			
			log.Info("🔍 Found URL in message", zap.String("url", word))
			c.findAndNotifyUsers(ctx, word, parsedMessage)
		}
	}

	if urlsFound == 0 {
		log.Debug("No URLs found in message")
	}
}

func isURL(text string) bool {
	text = strings.ToLower(text)
	return strings.HasPrefix(text, "http://") ||
		strings.HasPrefix(text, "https://")
}

func truncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength] + "..."
}
