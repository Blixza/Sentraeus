package bot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (b *Bot) handleStart(_ context.Context, _ int64, args ...string) string {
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

func (b *Bot) handleHelp(_ context.Context, _ int64, args ...string) string {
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

func (b *Bot) handleServices(_ context.Context, chatID int64, _ ...string) string {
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

// internal/bot/handler.go.
func (b *Bot) handleToken(ctx context.Context, chatID int64, token string) {
	log := logger.FromContext(ctx)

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
	userID, ok := claims["user_id"].(string)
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
		zap.String("user_id", userID),
		zap.Any("claims", claims),
	)

	tokenSignature := b.extractTokenSignature(token)

	err = b.redisRepo.SaveTokenMapping(ctx, tokenSignature, chatID)
	if err != nil {
		log.Error("failed to save token mapping in Redis",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
		b.sendMessage(ctx, chatID, "❌ Ошибка при сохранении токена. Попробуйте позже.")

		return
	}

	err = b.redisRepo.SaveUserIDMapping(ctx, userID, chatID)
	if err != nil {
		log.Warn("failed to save user_id mapping in Redis",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
	}

	services := b.getUserServices(ctx, token)

	serviceURLs := make([]string, 0, len(services))
	for i, service := range services {
		serviceURLs[i] = service.URL
	}

	err = b.redisRepo.SaveUserServices(ctx, chatID, serviceURLs)
	if err != nil {
		log.Error("failed to save user services in Redis",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
	}

	// Обновляем кэш в памяти
	b.UpdateUserCache(chatID, services)

	log.Info("user data saved",
		zap.Int64("chat_id", chatID),
		zap.String("user_id", userID),
		zap.Int("services_count", len(services)),
	)

	// Отправляем ответ пользователю
	var response strings.Builder
	fmt.Fprintf(&response, "✅ *Токен успешно сохранен!*\n\n"+
		"👤 User ID: `%s`\n"+
		"📱 Chat ID: `%d`\n"+
		"📊 Сервисов: *%d*\n\n",
		userID,
		chatID,
		len(services))

	if len(services) > 0 {
		response.WriteString("*Ваши сервисы:*\n")

		for i, service := range services {
			fmt.Fprintf(&response, "%d. `%s`\n", i+1, service.URL)
		}

		response.WriteString("\nТеперь я буду отслеживать эти сервисы.")
	} else {
		response.WriteString("У вас пока нет сервисов для мониторинга.")
	}

	b.sendMessage(ctx, chatID, response.String())
}

// Метод для валидации JWT токена.
func (b *Bot) validateJWTToken(ctx context.Context, tokenString string) (jwt.MapClaims, error) {
	log := logger.FromContext(ctx)

	// Парсим токен без проверки подписи, только чтобы получить claims
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())

	token, _, err := parser.ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse JWT: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid JWT claims format")
	}

	aud, err := claims.GetAudience()
	found := slices.Contains(aud, "bot")

	if !found {
		return nil, fmt.Errorf("audience 'bot' not found in: %v", aud)
	}

	iss, err := claims.GetIssuer()
	if err != nil {
		return nil, fmt.Errorf("issuer not found in JWT claims: %w", err)
	}

	log.Debug("JWT issuer", zap.String("iss", iss))

	sub, err := claims.GetSubject()
	if err != nil {
		return nil, fmt.Errorf("subject not found in JWT claims: %w", err)
	}

	log.Debug("JWT subject", zap.String("sub", sub))

	exp, err := claims.GetExpirationTime()

	if err == nil {
		expTime := time.Unix(exp.Unix(), 0)
		if time.Now().After(expTime) {
			log.Warn("JWT token is expired",
				zap.Time("expired_at", expTime),
				zap.Time("now", time.Now()),
			)

			return nil, errors.New("token is expired")
		}
	}

	iat, err := claims.GetIssuedAt()
	if err != nil {
		return nil, fmt.Errorf("issued_at not found in JWT claims: %w", err)
	}

	log.Debug("JWT issued_at", zap.Int64("iat", iat.Unix()))

	if _, ok := claims["user_id"].(string); !ok {
		return nil, errors.New("user_id claim is missing")
	}

	return claims, nil
}

func (b *Bot) extractTokenSignature(token string) string {
	sha := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sha[:])
}

func (b *Bot) getUserServices(ctx context.Context, token string) []Service {
	log := logger.FromContext(ctx)

	// Извлекаем claims для получения user_id
	claims, err := b.validateJWTToken(ctx, token)
	if err != nil {
		log.Error("failed to parse token for getting services",
			zap.Error(err),
		)

		return nil
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		log.Error("user_id not found in token claims")

		return nil
	}

	// Используем user_id для получения сервисов
	services, err := b.getServices(ctx, "http://projectservice:8080/project/", "http://projectservice:8080/project/", token)
	if err != nil {
		log.Error("failed to load user services",
			zap.String("user_id", userID),
			zap.Error(err),
		)

		return nil
	}

	log.Info("loaded user services",
		zap.String("user_id", userID),
		zap.Int("services_count", len(services)),
	)

	return services
}

func (b *Bot) getServices(ctx context.Context, urlProjects, urlServices, token string) ([]Service, error) {
	log := logger.FromContext(ctx)
	log.Info("Getting all services from projects")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	projects, err := b.getProjects(ctx, client, urlProjects, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}

	allServices := make([]Service, 0)

	for _, project := range projects.Data {
		services, err := b.getServicesForProject(ctx, client, urlServices, token, project.ID)
		if err != nil {
			continue
		}

		allServices = append(allServices, services...)
	}

	return allServices, nil
}

// Service represents a service.
type Service struct {
	ID         uuid.UUID `json:"id"`
	ProjectID  uuid.UUID `json:"projectId"`
	Name       string    `json:"name"`
	URL        string    `json:"url"`
	Method     string    `json:"method"`
	Status     int       `json:"status"`
	Interval   int       `json:"interval"`
	RetryCount int       `json:"retryCount"`
	Timeout    int       `json:"timeout"`
}

// ServicesResponse represents the response from the project service.
type ServicesResponse struct {
	Status  int       `json:"status"`
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    []Service `json:"data"`
}

func (b *Bot) getServicesForProject(
	ctx context.Context,
	client *http.Client,
	baseURL, token string,
	projectID uuid.UUID,
) ([]Service, error) {
	log := logger.FromContext(ctx)

	url := fmt.Sprintf("%s/%s", baseURL, projectID.String())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
			return []Service{}, nil
		}

		body, _ := io.ReadAll(resp.Body)

		return nil, fmt.Errorf("unexpected status code %d for project %d: %s", resp.StatusCode, projectID, string(body))
	}

	var apiServices ServicesResponse

	err = json.UnmarshalRead(resp.Body, &apiServices)
	if err != nil {
		log.Error("Failed to parse services JSON",
			zap.String("project_id", projectID.String()),
			zap.Error(err))

		return nil, fmt.Errorf("failed to parse services JSON for project %d: %w", projectID, err)
	}

	return apiServices.Data, nil
}

// ProjectResponse represents the response from the project service.
type ProjectResponse struct {
	Status  int              `json:"status"`
	Success bool             `json:"success"`
	Message string           `json:"message"`
	Data    []domain.Project `json:"data"`
}

func (b *Bot) getProjects(ctx context.Context, client *http.Client, url, token string) (ProjectResponse, error) {
	log := logger.FromContext(ctx)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ProjectResponse{}, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return ProjectResponse{}, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)

		return ProjectResponse{}, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var projects ProjectResponse

	err = json.UnmarshalRead(resp.Body, &projects)
	if err != nil {
		log.Error("Failed to parse services JSON",
			zap.Error(err),
		)

		return ProjectResponse{}, fmt.Errorf("failed to parse projects JSON: %w", err)
	}

	return projects, nil
}
