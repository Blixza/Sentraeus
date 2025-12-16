package bot

import (
	"context"
	"fmt"
	"strings"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"

	"go.uber.org/zap"
)

func (b *Bot) handleStart(ctx context.Context, chatID int64, args ...string) string {
	return `*Добро пожаловать в мониторинг сервисов!*

Я буду отслеживать ваши сервисы в системе и уведомлять вас о важных событиях.

*Как начать работу:*
1. Отправьте мне ваш токен авторизации
2. Я получу список ваших сервисов
3. Начну отслеживать их в сообщениях Kafka

*Доступные команды:*
/start - начать работу
/help - помощь
/services - показать мои сервисы

Отправьте ваш токен, чтобы начать.`
}

func (b *Bot) handleHelp(ctx context.Context, chatID int64, args ...string) string {
	return `*Помощь*

*Основные команды:*
/start - начать работу с ботом
/help - показать это сообщение
/services - показать список ваших сервисов

*Как это работает:*
1. Вы отправляете токен авторизации
2. Бот получает список ваших сервисов
3. Бот мониторит состояние сервисов
4. При изменении статуса сервиса отправляет уведомление`
}

func (b *Bot) handleServices(ctx context.Context, chatID int64, args ...string) string {
	services := b.GetUserServices(chatID)

	if len(services) == 0 {
		return "У вас нет сохраненных сервисов. Отправьте токен для добавления сервисов."
	}

	var sb strings.Builder
	sb.WriteString("*Ваши сервисы:*\n\n")

	for i, service := range services {
		sb.WriteString(fmt.Sprintf("%d. `%s`\n", i+1, service))
	}

	sb.WriteString(fmt.Sprintf("\nВсего: *%d* сервисов", len(services)))
	return sb.String()
}

func (b *Bot) handleToken(ctx context.Context, chatID int64, token string) {
	log := logger.LoggerFromContext(ctx)

	log.Info("received token",
		zap.Int64("chat_id", chatID),
		zap.Int("token_length", len(token)),
	)

	user := &domain.User{
		ChatID: chatID,
		Token:  token,
	}

	if err := b.repo.SaveUser(ctx, user); err != nil {
		log.Error("failed to save user",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
		b.sendMessage(ctx, chatID, "Ошибка при сохранении токена. Попробуйте позже.")
		return
	}

	services := b.getUserServices(ctx, token)

	for _, service := range services {
		service := &domain.Service{
			ChatID: chatID,
			URL:    service.URL,
		}

		if err := b.repo.SaveService(ctx, service); err != nil {
			log.Error("Failed to save service",
				zap.Int64("chat_id", chatID),
				zap.String("service", service.URL),
				zap.Error(err),
			)
		}
	}

	b.UpdateUserCache(chatID, services)

	log.Info("user services saved and cache updated",
		zap.Int64("chat_id", chatID),
		zap.Int("services_count", len(services)),
		zap.Any("services", services),
	)

	response := fmt.Sprintf(
		"*Токен успешно сохранен!*\n\n"+
			"Найдено сервисов: *%d*\n\n",
		len(services),
	)

	for i, service := range services {
		response += fmt.Sprintf("%d. `%s`\n", i+1, service)
	}

	response += "\nТеперь я буду отслеживать эти сервисы."
	b.sendMessage(ctx, chatID, response)
}

func (b *Bot) getUserServices(ctx context.Context, token string) []*domain.Service {

	log := logger.LoggerFromContext(ctx)

	services, err := b.repo.GetAllServices(ctx, "http://projectservice:8080", "http://projectservice:8080", token)
	if err != nil {
		log.Error("failed to load user services from database",
			zap.Error(err),
		)
		return nil
	}

	return services
}
