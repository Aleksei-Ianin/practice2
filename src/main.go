package main

import "fmt"

func main() {
	fmt.Println("========== Демонстрация паттернов Observer + Factory Method ==========")
	fmt.Println("Система уведомлений\n")

	// ==================== Часть 1: Паттерн Observer ====================
	fmt.Println("--- Часть 1: Работа паттерна Observer ---")

	// Создаем сервис уведомлений (издатель)
	service := NewNotificationService()

	// Создаем наблюдателей (каналы уведомлений)
	emailNotifier := NewEmailNotifier("user@example.com", "smtp.gmail.com:587")
	smsNotifier := NewSmsNotifier("+79001234567", "SECRET_API_KEY_123")
	pushNotifier := NewPushNotifier("device-token-abc-123-xyz")

	// Подписываем наблюдателей
	fmt.Println("\n1. Подписка наблюдателей:")
	service.Subscribe(emailNotifier)
	service.Subscribe(smsNotifier)
	service.Subscribe(pushNotifier)

	// Отправляем первое событие
	fmt.Println("\n2. Отправка события 'новый_заказ':")
	eventData1 := map[string]interface{}{
		"subject": "Новый заказ",
		"message": "Ваш заказ #12345 подтвержден",
	}
	service.SendEvent("новый_заказ", eventData1)

	// Отписываем один канал и отправляем второе событие
	fmt.Println("\n3. Отписка SMS-канала:")
	service.Unsubscribe(smsNotifier)

	fmt.Println("\n4. Отправка события 'акция':")
	eventData2 := map[string]interface{}{
		"subject": "Специальное предложение",
		"message": "Скидка 20% на весь ассортимент!",
	}
	service.SendEvent("акция", eventData2)

	// ==================== Часть 2: Паттерн Factory Method ====================
	fmt.Println("\n\n--- Часть 2: Работа паттерна Factory Method ---")

	// Создаем реестр фабрик
	registry := NewNotifierFactoryRegistry()

	// Регистрируем фабрики
	fmt.Println("\n1. Регистрация фабрик:")
	registry.Register(NewEmailNotifierFactory())
	registry.Register(NewSmsNotifierFactory())
	registry.Register(NewPushNotifierFactory())

	// Конфигурации для разных пользователей
	userConfigs := []struct {
		name    string
		notifierType string
		config  map[string]interface{}
	}{
		{
			name:    "Иван Петров",
			notifierType: "EmailNotifier",
			config: map[string]interface{}{
				"email":      "ivan@example.com",
				"smtp_host":  "smtp.yandex.ru:465",
			},
		},
		{
			name:    "Мария Смирнова",
			notifierType: "SmsNotifier",
			config: map[string]interface{}{
				"phone_number": "+79111234567",
				"api_key":      "MARIA_SMS_KEY_2024",
			},
		},
		{
			name:    "Алексей Козлов",
			notifierType: "PushNotifier",
			config: map[string]interface{}{
				"device_token": "ios-device-token-98765",
			},
		},
	}

	// Создаем уведомители через фабрики
	fmt.Println("\n2. Создание уведомителей через фабрики:")
	var notifiers []Observer

	for _, uc := range userConfigs {
		fmt.Printf("\n   Создание для %s (тип: %s):\n", uc.name, uc.notifierType)
		notifier, err := registry.Create(uc.notifierType, uc.config)
		if err != nil {
			fmt.Printf("   Ошибка: %v\n", err)
			continue
		}
		notifiers = append(notifiers, notifier)
	}

	// ==================== Часть 3: Комбинированное использование ====================
	fmt.Println("\n\n--- Часть 3: Комбинированное использование Observer + Factory Method ---")
	fmt.Println("Создаем новый сервис уведомлений и подписываем созданных через фабрики наблюдателей")

	// Создаем новый сервис
	combinedService := NewNotificationService()

	// Подписываем всех созданных уведомителей
	for _, notifier := range notifiers {
		combinedService.Subscribe(notifier)
	}

	// Отправляем комбинированное уведомление
	fmt.Println("\nОтправка массового уведомления 'технические_работы':")
	eventData3 := map[string]interface{}{
		"message": "Проводятся технические работы с 02:00 до 04:00",
	}
	combinedService.SendEvent("технические_работы", eventData3)

	fmt.Println("\n========== Демонстрация завершена ==========")
}