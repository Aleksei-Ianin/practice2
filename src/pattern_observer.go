package main

import "fmt"

// Observer определяет интерфейс для всех наблюдателей (каналов уведомлений)
type Observer interface {
	Update(eventType string, data interface{})
}

// Subject определяет интерфейс для издателя
type Subject interface {
	Subscribe(observer Observer)
	Unsubscribe(observer Observer)
	Notify(eventType string, data interface{})
}

// NotificationService — конкретный издатель, управляющий уведомлениями
type NotificationService struct {
	observers []Observer
}

// NewNotificationService создает новый сервис уведомлений
func NewNotificationService() *NotificationService {
	return &NotificationService{
		observers: make([]Observer, 0),
	}
}

// Subscribe добавляет нового наблюдателя
func (n *NotificationService) Subscribe(observer Observer) {
	n.observers = append(n.observers, observer)
	fmt.Printf("[Сервис] Подписан новый наблюдатель: %T\n", observer)
}

// Unsubscribe удаляет наблюдателя
func (n *NotificationService) Unsubscribe(observer Observer) {
	for i, obs := range n.observers {
		if obs == observer {
			n.observers = append(n.observers[:i], n.observers[i+1:]...)
			fmt.Printf("[Сервис] Отписан наблюдатель: %T\n", observer)
			break
		}
	}
}

// Notify оповещает всех наблюдателей о событии
func (n *NotificationService) Notify(eventType string, data interface{}) {
	fmt.Printf("\n[Сервис] Рассылка события: %s\n", eventType)
	for _, observer := range n.observers {
		observer.Update(eventType, data)
	}
}

// SendEvent — публичный метод для отправки события
func (n *NotificationService) SendEvent(eventType string, data map[string]interface{}) {
	n.Notify(eventType, data)
}

// EmailNotifier — наблюдатель для email-уведомлений
type EmailNotifier struct {
	email   string
	smtpHost string
}

// NewEmailNotifier создает новый email-уведомитель
func NewEmailNotifier(email, smtpHost string) *EmailNotifier {
	return &EmailNotifier{
		email:    email,
		smtpHost: smtpHost,
	}
}

// Update реализует интерфейс Observer
func (e *EmailNotifier) Update(eventType string, data interface{}) {
	if dict, ok := data.(map[string]interface{}); ok {
		subject := "Уведомление"
		if s, ok := dict["subject"].(string); ok {
			subject = s
		}
		message := "Нет сообщения"
		if m, ok := dict["message"].(string); ok {
			message = m
		}
		fmt.Printf("  [EMAIL → %s] через %s: %s - %s\n", 
			e.email, e.smtpHost, subject, message)
	}
}

// SmsNotifier — наблюдатель для SMS-уведомлений
type SmsNotifier struct {
	phoneNumber string
	apiKey      string
}

// NewSmsNotifier создает новый SMS-уведомитель
func NewSmsNotifier(phoneNumber, apiKey string) *SmsNotifier {
	return &SmsNotifier{
		phoneNumber: phoneNumber,
		apiKey:      apiKey,
	}
}

// Update реализует интерфейс Observer
func (s *SmsNotifier) Update(eventType string, data interface{}) {
	if dict, ok := data.(map[string]interface{}); ok {
		message := "Уведомление"
		if m, ok := dict["message"].(string); ok {
			message = m
		}
		// Скрываем часть API-ключа для безопасности
		keyPreview := s.apiKey
		if len(keyPreview) > 4 {
			keyPreview = keyPreview[:4] + "..."
		}
		fmt.Printf("  [SMS → %s] (API key: %s): %s - %s\n", 
			s.phoneNumber, keyPreview, eventType, message)
	}
}

// PushNotifier — наблюдатель для push-уведомлений
type PushNotifier struct {
	deviceToken string
}

// NewPushNotifier создает новый push-уведомитель
func NewPushNotifier(deviceToken string) *PushNotifier {
	return &PushNotifier{
		deviceToken: deviceToken,
	}
}

// Update реализует интерфейс Observer
func (p *PushNotifier) Update(eventType string, data interface{}) {
	tokenPreview := p.deviceToken
	if len(tokenPreview) > 8 {
		tokenPreview = tokenPreview[:8] + "..."
	}
	fmt.Printf("  [PUSH → %s]: событие %s\n", tokenPreview, eventType)
}