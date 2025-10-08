# TODO

флоу консьюмера
1) Выбор брокера (nats/rabbitmq/kafka)
2) Тест коннекта к брокеру
3) Выбор действия (consume messages)
4) Конфигурация подписки на основе брокера:
   4.1) Kafka: topic + consumer group + d
   4.2) RabbitMQ: queue + exchange (опционально) + binding key
   4.3) NATS: subject (может быть wildcard)
5) Старт консьюминга
6) Отображение входящих сообщений в реальном времени
7) Стоп консьюминга

флоу продюсера
1) выбор брокера
2) тест конна
3) выбор действия (продюсе месэдж)
4) валидация запроса на основе брокера
    4.1) кафка topic string + message any
    4.2) рэбит exchange string + routing key string + message any
    4.3) натс subject string + message any
5) Отправка сообщения в брокер по идентификаторам