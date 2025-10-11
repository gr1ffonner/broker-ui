# Broker UI Frontend

Простой веб-интерфейс для управления message brokers (Kafka, RabbitMQ, NATS).

## 🏗️ Структура проекта

```
broker-client-frontend/
├── index.html                 # Главная страница (загружает экраны динамически)
├── README.md                  # Документация проекта
│
├── css/                       # Стили
│   ├── main.css              # Общие стили (кнопки, карточки, утилиты)
│   ├── home.css              # Стили домашнего экрана
│   ├── connection.css        # Стили экрана подключения
│   └── broker.css            # Стили дашборда брокера
│
├── js/                       # JavaScript модули
│   ├── main.js              # Главная логика приложения
│   ├── api.js               # API клиент для backend
│   ├── home.js              # Логика домашнего экрана
│   ├── connection.js        # Логика подключения к брокеру
│   └── broker.js            # Логика дашборда брокера
│
└── screens/                  # HTML экраны
    ├── home.html            # Домашний экран (выбор брокера)
    ├── connection.html      # Экран подключения (DSN + тест)
    └── broker.html          # Дашборд брокера (Consumer/Producer)
```

## 🚀 Функциональность

### 1. Домашний экран
- Выбор брокера (Kafka, RabbitMQ, NATS)
- Красивые карточки с описанием

### 2. Экран подключения
- Ввод DSN для выбранного брокера
- Тест подключения
- Переход к дашборду при успехе

### 3. Дашборд брокера
**Consumer секция:**
- Создание consumer'а с настройками
- Список активных consumer'ов
- Управление consumer'ами (Start/Stop/Remove)
- Получение статуса
- Просмотр сообщений (планируется)

**Producer секция:**
- Публикация сообщений
- Настройки для разных брокеров

## 🛠️ Технологии

- **Vanilla JavaScript** (ES6 modules)
- **CSS Grid/Flexbox** для layout
- **Fetch API** для HTTP запросов
- **Модульная архитектура** для удобства разработки

## 📡 API Integration

Интеграция с backend API:
- `POST /api/v1/broker/test-connection` - тест подключения
- `POST /api/v1/consumer/create-consumer` - создание consumer'а
- `GET /api/v1/consumer/get-active-consumers` - список активных consumer'ов
- `POST /api/v1/consumer/start-consuming` - запуск consumer'а
- `POST /api/v1/consumer/stop-consuming` - остановка consumer'а
- `POST /api/v1/consumer/remove-consumer` - удаление consumer'а
- `GET /api/v1/consumer/get-consumer-status` - статус consumer'а
- `POST /api/v1/producer/publish-message` - публикация сообщения

## 🎯 Планы развития

1. **WebSocket/SSE** для real-time сообщений
2. **Polling** для автообновления списков
3. **React migration** для лучшего UX
4. **Роутинг** между экранами
5. **Сохранение настроек** в localStorage

## 🔧 Запуск

1. Запустите backend сервер на порту 8080
2. Откройте `index.html` в браузере
3. Или используйте live server для разработки

## 📝 Особенности

- **Модульная архитектура** - легко добавлять новые экраны
- **Responsive design** - работает на мобильных
- **Debug режим** - подробные логи в консоли
- **Toast уведомления** - обратная связь пользователю
- **Валидация форм** - проверка данных перед отправкой

## 🐛 Отладка

Включите debug режим в консоли:
```javascript
window.DEBUG = true;  // Подробные логи
window.DEBUG = false; // Минимальные логи
```
