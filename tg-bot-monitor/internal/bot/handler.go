package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

// internal/bot/handler.go
func (b *Bot) handleToken(ctx context.Context, chatID int64, token string) {
	log := logger.LoggerFromContext(ctx)

	log.Info("received token",
		zap.Int64("chat_id", chatID),
		zap.Int("token_length", len(token)),
	)

	// Парсим и проверяем JWT токен
	claims, err := b.validateJWTToken(ctx, token)
	if err != nil {
		log.Error("invalid JWT token",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
		b.sendMessage(ctx, chatID, "❌ *Неверный токен*\n\nТокен должен быть действительным JWT с аудиторией 'bot'.")
		return
	}

	// Извлекаем user_id из claims
	userID, ok := claims["user_id"].(float64)
	if !ok {
		log.Error("user_id not found in JWT claims",
			zap.Int64("chat_id", chatID),
			zap.Any("claims", claims),
		)
		b.sendMessage(ctx, chatID, "❌ *Неверный токен*\n\nТокен должен содержать user_id.")
		return
	}

	log.Info("valid JWT token received",
		zap.Int64("chat_id", chatID),
		zap.Float64("user_id", userID),
		zap.Any("claims", claims),
	)

	// Сохраняем связь токен -> chat_id в Redis
	// Вместо полного токена можно сохранять его часть или подпись
	tokenSignature := b.extractTokenSignature(token)
	if err := b.redisRepo.SaveTokenMapping(ctx, tokenSignature, chatID); err != nil {
		log.Error("failed to save token mapping in Redis",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
		b.sendMessage(ctx, chatID, "❌ Ошибка при сохранении токена. Попробуйте позже.")
		return
	}

	// Сохраняем связь user_id -> chat_id тоже
	if err := b.redisRepo.SaveUserIDMapping(ctx, int64(userID), chatID); err != nil {
		log.Warn("failed to save user_id mapping in Redis",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
	}

	// Получаем сервисы пользователя по токену
	services := b.getUserServices(ctx, token)

	// Сохраняем сервисы в Redis и памяти
	var serviceURLs []string
	for _, service := range services {
		serviceURLs = append(serviceURLs, service.URL)
	}

	// Сохраняем список сервисов пользователя в Redis
	if err := b.redisRepo.SaveUserServices(ctx, chatID, serviceURLs); err != nil {
		log.Error("failed to save user services in Redis",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
	}

	// Обновляем кэш в памяти
	b.UpdateUserCache(chatID, services)

	log.Info("user data saved",
		zap.Int64("chat_id", chatID),
		zap.Int64("user_id", int64(userID)),
		zap.Int("services_count", len(services)),
	)

	// Отправляем ответ пользователю
	response := fmt.Sprintf(
		"✅ *Токен успешно сохранен!*\n\n"+
			"👤 User ID: `%d`\n"+
			"📱 Chat ID: `%d`\n"+
			"📊 Сервисов: *%d*\n\n",
		int64(userID),
		chatID,
		len(services),
	)

	if len(services) > 0 {
		response += "*Ваши сервисы:*\n"
		for i, service := range services {
			response += fmt.Sprintf("%d. `%s`\n", i+1, service.URL)
		}
		response += "\nТеперь я буду отслеживать эти сервисы."
	} else {
		response += "У вас пока нет сервисов для мониторинга."
	}

	b.sendMessage(ctx, chatID, response)
}

// Метод для валидации JWT токена
func (b *Bot) validateJWTToken(ctx context.Context, tokenString string) (jwt.MapClaims, error) {
	log := logger.LoggerFromContext(ctx)

	// Парсим токен без проверки подписи, только чтобы получить claims
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())

	token, _, err := parser.ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse JWT: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid JWT claims format")
	}

	// Проверяем аудиторию (aud claim)
	aud, err := claims.GetAudience()
	if err != nil {
		// Если нет аудитории, проверяем как строку
		if audStr, ok := claims["aud"].(string); ok {
			if audStr != "bot" {
				return nil, fmt.Errorf("invalid audience: %s, expected 'bot'", audStr)
			}
		} else {
			return nil, fmt.Errorf("aud claim is missing or invalid")
		}
	} else {
		// Проверяем массив аудиторий
		found := false
		for _, a := range aud {
			if a == "bot" {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("audience 'bot' not found in: %v", aud)
		}
	}

	// Проверяем issuer (iss claim) - опционально
	if iss, ok := claims["iss"].(string); ok && iss != "" {
		log.Debug("JWT issuer", zap.String("iss", iss))
	}

	// Проверяем subject (sub claim) - опционально
	if sub, ok := claims["sub"].(string); ok && sub != "" {
		log.Debug("JWT subject", zap.String("sub", sub))
	}

	// Проверяем expiration (exp claim) - опционально, если есть
	if exp, ok := claims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		if time.Now().After(expTime) {
			log.Warn("JWT token is expired",
				zap.Time("expired_at", expTime),
				zap.Time("now", time.Now()),
			)
			// Можно вернуть ошибку или просто предупредить в логах
			return nil, fmt.Errorf("token is expired")
		}
	}

	// Проверяем issued at (iat claim) - опционально
	if iat, ok := claims["iat"].(float64); ok {
		iatTime := time.Unix(int64(iat), 0)
		if time.Now().Before(iatTime) {
			log.Warn("JWT token issued in future",
				zap.Time("issued_at", iatTime),
				zap.Time("now", time.Now()),
			)
		}
	}

	// Проверяем наличие user_id
	if _, ok := claims["user_id"]; !ok {
		return nil, fmt.Errorf("user_id claim is missing")
	}

	return claims, nil
}

// Извлекаем часть токена для хранения в Redis (например, последние 32 символа)
func (b *Bot) extractTokenSignature(token string) string {
	// Можно использовать последнюю часть токена после последней точки
	parts := strings.Split(token, ".")
	if len(parts) >= 3 {
		return parts[2][:min(32, len(parts[2]))]
	}

	// Или просто хеш токена
	return fmt.Sprintf("%x", token)[:32]
}

func (b *Bot) getUserServices(ctx context.Context, token string) []*domain.Service {
	log := logger.LoggerFromContext(ctx)

	// Извлекаем claims для получения user_id
	claims, err := b.validateJWTToken(ctx, token)
	if err != nil {
		log.Error("failed to parse token for getting services",
			zap.Error(err),
		)
		return nil
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		log.Error("user_id not found in token claims")
		return nil
	}

	// Используем user_id для получения сервисов
	services, err := b.getServices(ctx, "http://projectservice:8080", "http://projectservice:8080", token)
	if err != nil {
		log.Error("failed to load user services",
			zap.Int64("user_id", int64(userID)),
			zap.Error(err),
		)
		return nil
	}

	log.Info("loaded user services",
		zap.Int64("user_id", int64(userID)),
		zap.Int("services_count", len(services)),
	)

	return services
}

func (b *Bot) getServices(ctx context.Context, urlProjects, urlServices, token string) ([]*domain.Service, error) {
	log := logger.LoggerFromContext(ctx)
	log.Info("Getting all services from projects")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	projects, err := b.getProjects(ctx, client, urlProjects, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}

	allServices := make([]*domain.Service, 0)

	for _, project := range projects {
		services, err := b.getServicesForProject(ctx, client, urlServices, token, project.ID)
		if err != nil {

			continue
		}

		allServices = append(allServices, services...)
	}

	return allServices, nil
}

func (b *Bot) getServicesForProject(ctx context.Context, client *http.Client, baseURL, token string, projectID uuid.UUID) ([]*domain.Service, error) {
	log := logger.LoggerFromContext(ctx)

	url := fmt.Sprintf("%s/project_id=%d", baseURL, projectID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for project %d: %w", projectID, err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request for project %d: %w", projectID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return []*domain.Service{}, nil
		}

		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d for project %d: %s", resp.StatusCode, projectID, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body for project %d: %w", projectID, err)
	}

	var apiServices []struct {
		ID        int       `json:"id"`
		ProjectID int       `json:"project_id"`
		Name      string    `json:"name"`
		URL       string    `json:"url"`
		ChatID    int64     `json:"chat_id"`
		CreatedAt time.Time `json:"created_at"`
	}

	if err := json.Unmarshal(body, &apiServices); err != nil {
		log.Error("Failed to parse services JSON",
			zap.String("project_id", projectID.String()),
			zap.String("response_body", string(body)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to parse services JSON for project %d: %w", projectID, err)
	}

	services := make([]*domain.Service, 0, len(apiServices))
	for _, apiService := range apiServices {
		service := &domain.Service{
			ID:        int64(apiService.ID),
			Name:      apiService.Name,
			URL:       apiService.URL,
			ChatID:    apiService.ChatID,
			CreatedAt: apiService.CreatedAt,
		}
		services = append(services, service)
	}

	return services, nil
}

func (b *Bot) getProjects(ctx context.Context, client *http.Client, url, token string) ([]domain.Project, error) {
	log := logger.LoggerFromContext(ctx)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var projects []domain.Project
	if err := json.Unmarshal(body, &projects); err != nil {
		log.Error("Failed to parse services JSON",
			zap.String("response_body", string(body)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to parse projects JSON: %w", err)
	}

	return projects, nil
}
