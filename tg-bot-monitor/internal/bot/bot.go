package bot

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"
	repository_redis "tg-bot-monitor/internal/repository/redis"
	"tg-bot-monitor/pkg/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/zap"
)

type Bot struct {
	api        *tgbotapi.BotAPI
	redisRepo  *repository_redis.RedisRepository
	handlers   map[string]HandlerFunc
	userCaches map[int64][]string
	cacheTTL   time.Duration
	mu         sync.RWMutex
	stopChan   chan struct{}
}

type HandlerFunc func(ctx context.Context, chatID int64, args ...string) string

func New(ctx context.Context, token string, redisRepo *repository_redis.RedisRepository) (*Bot, error) {
	log := logger.LoggerFromContext(ctx)

	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Info("token", zap.String("token", token))
		return nil, fmt.Errorf("failed to create Telegram bot: %w", err)
	}

	bot := &Bot{
		api:        api,
		redisRepo:  redisRepo,
		handlers:   make(map[string]HandlerFunc),
		userCaches: make(map[int64][]string),
		cacheTTL:   5 * time.Minute,
		stopChan:   make(chan struct{}),
	}

	bot.registerHandlers()

	log.Info("bot authorized", zap.String("username", bot.api.Self.UserName))
	return bot, nil
}

func (b *Bot) FindUsersByService(ctx context.Context, serviceURL string) ([]int64, error) {
	log := logger.LoggerFromContext(ctx)

	log.Debug("searching for users with service",
		zap.String("service_url", serviceURL),
	)

	b.mu.RLock()
	defer b.mu.RUnlock()

	var foundUsers []int64
	for chatID, services := range b.userCaches {
		for _, service := range services {
			if strings.EqualFold(service, serviceURL) {
				foundUsers = append(foundUsers, chatID)
				break
			}
		}
	}

	log.Info("found users for service",
		zap.String("service_url", serviceURL),
		zap.Int("user_count", len(foundUsers)),
		zap.Any("user_ids", foundUsers),
	)

	return foundUsers, nil
}

// Метод для получения chat_id по токену из Redis
func (b *Bot) GetChatIDByToken(ctx context.Context, token string) (int64, error) {
	if b.redisRepo == nil {
		return 0, fmt.Errorf("redis repository is not initialized")
	}

	return b.redisRepo.GetChatIDByToken(ctx, token)
}

// Метод для сохранения пользователя (токен + chat_id)
func (b *Bot) SaveUserToken(ctx context.Context, chatID int64, token string) error {
	if b.redisRepo == nil {
		return fmt.Errorf("redis repository is not initialized")
	}

	return b.redisRepo.SaveTokenMapping(ctx, token, chatID)
}

func (b *Bot) GetAllUsersServices() map[int64][]string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make(map[int64][]string, len(b.userCaches))
	for chatID, services := range b.userCaches {
		servicesCopy := make([]string, len(services))
		copy(servicesCopy, services)
		result[chatID] = servicesCopy
	}

	return result
}

func (b *Bot) registerHandlers() {
	b.handlers["start"] = b.handleStart
	b.handlers["help"] = b.handleHelp
	b.handlers["services"] = b.handleServices
}

func (b *Bot) Start(ctx context.Context) error {
	log := logger.LoggerFromContext(ctx)

	log.Info("starting Telegram bot...")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Info("bot is now listening for commands...")

	for {
		select {
		case update := <-updates:
			b.handleUpdate(ctx, update)
		case <-ctx.Done():
			return ctx.Err()
		case <-b.stopChan:
			return nil
		}
	}
}

func (b *Bot) Stop(ctx context.Context) error {
	log := logger.LoggerFromContext(ctx)

	log.Info("stopping Telegram bot...")
	close(b.stopChan)
	return nil
}

func (b *Bot) handleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	chatID := update.Message.Chat.ID
	log := logger.LoggerFromContext(ctx)

	log.Debug("received update",
		zap.Int64("chat_id", chatID),
		zap.String("text", update.Message.Text),
		zap.Bool("is_command", update.Message.IsCommand()),
	)

	if update.Message.IsCommand() {
		command := update.Message.Command()
		log.Info("processing command",
			zap.String("command", command),
			zap.String("full_text", update.Message.Text),
		)

		b.handleCommand(ctx, chatID, command)
		return
	}

	if update.Message.Text != "" {
		b.handleToken(ctx, chatID, update.Message.Text)
	}
}

func (b *Bot) handleCommand(ctx context.Context, chatID int64, command string) {
	log := logger.LoggerFromContext(ctx)

	command = strings.ToLower(command)

	log.Debug("looking for handler",
		zap.String("command", command),
		zap.Int("handlers_count", len(b.handlers)),
	)

	handler, exists := b.handlers[command]
	if !exists {
		log.Warn("unknown command received",
			zap.String("command", command),
			zap.Int64("chat_id", chatID),
		)
		b.sendMessage(ctx, chatID, "Неизвестная команда. Используйте /help для списка команд.")
		return
	}

	log.Info("executing command handler",
		zap.String("command", command),
		zap.Int64("chat_id", chatID),
	)

	response := handler(ctx, chatID)
	b.sendMessage(ctx, chatID, response)

	log.Debug("command executed successfully",
		zap.String("command", command),
		zap.Int("response_length", len(response)),
	)
}

func (b *Bot) sendMessage(ctx context.Context, chatID int64, text string) {
	log := logger.LoggerFromContext(ctx)

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"

	log.Debug("sending message",
		zap.Int64("chat_id", chatID),
		zap.String("text_preview", utils.TruncateString(text, 50)),
	)

	_, err := b.api.Send(msg)
	if err != nil {
		log.Error("failed to send message",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
			zap.String("text_preview", utils.TruncateString(text, 100)),
		)
	} else {
		log.Debug("message sent successfully",
			zap.Int64("chat_id", chatID),
		)
	}
}

func (b *Bot) NotifyUser(ctx context.Context, chatID int64, serviceURL, message string) {
	notification := fmt.Sprintf(
		"*Изменён статус сервиса!*\n\n"+
			"*Сервис:* `%s`\n"+
			"*Сообщение:* %s\n"+
			"*Время:* %s",
		serviceURL,
		utils.TruncateString(message, 150),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	b.sendMessage(ctx, chatID, notification)
}

func (b *Bot) GetUserServices(chatID int64) []string {
	ctx := context.Background()

	// Сначала пробуем получить из кэша в памяти
	b.mu.RLock()
	if services, exists := b.userCaches[chatID]; exists && len(services) > 0 {
		b.mu.RUnlock()
		return services
	}
	b.mu.RUnlock()

	// Пробуем получить из Redis
	if b.redisRepo != nil {
		services, err := b.redisRepo.GetUserServices(ctx, chatID)
		if err == nil && len(services) > 0 {
			// Обновляем кэш в памяти
			b.mu.Lock()
			b.userCaches[chatID] = services
			b.mu.Unlock()
			return services
		}
	}

	// Если в Redis нет, возвращаем пустой список
	return []string{}
}

func (b *Bot) UpdateUserCache(chatID int64, services []*domain.Service) {
	b.mu.Lock()
	defer b.mu.Unlock()

	serviceURLs := make([]string, 0, len(services))
	for _, service := range services {
		serviceURLs = append(serviceURLs, service.URL)
	}

	b.userCaches[chatID] = serviceURLs

	// Также сохраняем в Redis
	if b.redisRepo != nil {
		ctx := context.Background()
		if err := b.redisRepo.SaveUserServices(ctx, chatID, serviceURLs); err != nil {
			log := logger.LoggerFromContext(ctx)
			log.Warn("failed to save user services to Redis",
				zap.Int64("chat_id", chatID),
				zap.Error(err),
			)
		}
	}
}

func (b *Bot) ClearUserCache(chatID int64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	delete(b.userCaches, chatID)

	// Также удаляем из Redis
	if b.redisRepo != nil {
		ctx := context.Background()
		if err := b.redisRepo.DeleteUserServices(ctx, chatID); err != nil {
			log := logger.LoggerFromContext(ctx)
			log.Warn("failed to delete user services from Redis",
				zap.Int64("chat_id", chatID),
				zap.Error(err),
			)
		}
	}
}

// Метод для массовой отправки уведомлений по токену
func (b *Bot) NotifyByToken(ctx context.Context, token, serviceURL, message string) error {
	chatID, err := b.GetChatIDByToken(ctx, token)
	if err != nil {
		return fmt.Errorf("failed to get chat ID by token: %w", err)
	}

	b.NotifyUser(ctx, chatID, serviceURL, message)
	return nil
}
