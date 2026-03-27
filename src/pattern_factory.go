package main

import (
	"fmt"
)

// NotifierFactory определяет интерфейс для фабрик уведомителей
type NotifierFactory interface {
	CreateNotifier(config map[string]interface{}) Observer
	GetType() string
}

// EmailNotifierFactory — фабрика для создания EmailNotifier
type EmailNotifierFactory struct{}

// NewEmailNotifierFactory создает новую фабрику email-уведомителей
func NewEmailNotifierFactory() *EmailNotifierFactory {
	return &EmailNotifierFactory{}
}

// CreateNotifier создает EmailNotifier на основе конфигурации
func (e *EmailNotifierFactory) CreateNotifier(config map[string]interface{}) Observer {
	email := "default@example.com"
	if e, ok := config["email"].(string); ok {
		email = e
	}
	smtpHost := "smtp.example.com"
	if s, ok := config["smtp_host"].(string); ok {
		smtpHost = s
	}
	return NewEmailNotifier(email, smtpHost)
}

// GetType возвращает тип фабрики
func (e *EmailNotifierFactory) GetType() string {
	return "EmailNotifier"
}

// SmsNotifierFactory — фабрика для создания SmsNotifier
type SmsNotifierFactory struct{}

// NewSmsNotifierFactory создает новую фабрику SMS-уведомителей
func NewSmsNotifierFactory() *SmsNotifierFactory {
	return &SmsNotifierFactory{}
}

// CreateNotifier создает SmsNotifier на основе конфигурации
func (s *SmsNotifierFactory) CreateNotifier(config map[string]interface{}) Observer {
	phoneNumber := "+70000000000"
	if p, ok := config["phone_number"].(string); ok {
		phoneNumber = p
	}
	apiKey := "DEFAULT_KEY"
	if a, ok := config["api_key"].(string); ok {
		apiKey = a
	}
	return NewSmsNotifier(phoneNumber, apiKey)
}

// GetType возвращает тип фабрики
func (s *SmsNotifierFactory) GetType() string {
	return "SmsNotifier"
}

// PushNotifierFactory — фабрика для создания PushNotifier
type PushNotifierFactory struct{}

// NewPushNotifierFactory создает новую фабрику push-уведомителей
func NewPushNotifierFactory() *PushNotifierFactory {
	return &PushNotifierFactory{}
}

// CreateNotifier создает PushNotifier на основе конфигурации
func (p *PushNotifierFactory) CreateNotifier(config map[string]interface{}) Observer {
	deviceToken := "default-token"
	if d, ok := config["device_token"].(string); ok {
		deviceToken = d
	}
	return NewPushNotifier(deviceToken)
}

// GetType возвращает тип фабрики
func (p *PushNotifierFactory) GetType() string {
	return "PushNotifier"
}

// NotifierFactoryRegistry — реестр фабрик для удобного управления
type NotifierFactoryRegistry struct {
	factories map[string]NotifierFactory
}

// NewNotifierFactoryRegistry создает новый реестр фабрик
func NewNotifierFactoryRegistry() *NotifierFactoryRegistry {
	return &NotifierFactoryRegistry{
		factories: make(map[string]NotifierFactory),
	}
}

// Register добавляет фабрику в реестр
func (r *NotifierFactoryRegistry) Register(factory NotifierFactory) {
	r.factories[factory.GetType()] = factory
	fmt.Printf("[Реестр] Зарегистрирована фабрика: %s\n", factory.GetType())
}

// Create создает уведомитель по типу и конфигурации
func (r *NotifierFactoryRegistry) Create(notifierType string, config map[string]interface{}) (Observer, error) {
	factory, exists := r.factories[notifierType]
	if !exists {
		return nil, fmt.Errorf("фабрика для типа '%s' не найдена", notifierType)
	}
	return factory.CreateNotifier(config), nil
}