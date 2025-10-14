# TODO

флоу консьюмера
1) Выбор брокера (nats/rabbitmq/kafka)
2) Тест коннекта к брокеру dsn
3) Выбор действия (consume messages)
4) Создание консьюмера
    4.1) client [consumer config] RabbitMQ: QueueName, Exchange, RoutingKey, IsDLQNeeded -> consumer id
5) Consume messages id 
    5.1) consumer_1.StartMessageConsuming
6) Stop consuming (remove consumer from consumers map + close connection)


######
consumers {
    consumer_1: true,
}
######

######
4) Конфигурация подписки на основе брокера:
   4.1) Kafka: topic + consumer group + d
   4.2) RabbitMQ: queue + exchange (опционально) + binding key
   4.3) NATS: subject (может быть wildcard)
#####


5) Старт консьюминга
6) Отображение входящих сообщений в реальном времени
7) Стоп консьюминга
основные сущности
сервис консьюмер оркестратор

кролик
натс
кафка


флоу продюсера
1) выбор брокера
2) тест конна
3) выбор действия (produce message)
4) валидация запроса на основе брокера
    4.1) кафка topic string + message any
    4.2) рэбит exchange string + routing key string + message any
    4.3) натс subject string + message any
5) Отправка сообщения в брокер по идентификаторам



# 2nd iteration refactoring
create conn feature, now all brokers conns connected on startup
handler to create client to broker
handler to remove that client
ui refactoring N pages per broker
