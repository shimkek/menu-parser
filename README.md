<h2>Google Sheets Menu parser microservice</h2>

<h3>Services</h3>

API - HTTP запросы, отправление тасков к worker через rabbitMQ, получение данных из mongoDB

Worker - парсинг Google Sheets таблиц, retries, паралелльная обработка в горутинах

MongoExpress UI http://localhost:8082

RabbitMQ UI http://localhost:15672

<h3>Характеристики</h3>

1. Персистенция данных
2. Sheet parsing retries и Dead Letter Queue
3. Graceful shutdown
4. Multi stage Dockerfiles и Docker compose

<h3> Создание Google Sheets Service Account </h3>

1. Создать Google Cloud Project
2. Включить Google Sheets API
3. Создать Service Account
4. Скачать ключ Service Account как json файл и поместить в корень проекта (переименовать в service-account.json)
5. Разрешить доступ Service Account к необходимым Google Sheets

<h3>Конфигурация проекта</h3>

1. Создать .env в корне проекта

```bash
MONGODB_URI=mongodb://root:example@mongodb:27017/
MONGODB_NAME=menu_parser
MONGO_MAX_POOL=100
MONGO_MIN_POOL=10

RABBITMQ_URL=amqp://admin:admin123@rabbitmq:5672/
RABBITMQ_HOST=rabbitmq
RABBITMQ_PORT=5672
RABBITMQ_USER=admin
RABBITMQ_PASSWORD=admin123
RABBITMQ_VHOST=/
```

2. Создать docker containers 
```bash
docker compose up
```

<h3>Примеры API запросов</h3>

<h4>POST localhost:8080/api/v1/parse/</h4>

<b>Request</b>
```json
{
    "spreadsheet_id":"1W4uHjftoO5S3jWJWpR9oH186KrwT2I8m7xFCz",
    "restaurant_name":"testname"
}
```
<b>Response</b>
```json
{
    "status": "queued",
    "task_id": "691b935782ec3392862eb268"
}
```

<h4>GET localhost:8080/api/v1/parse/{task_id}</h4>

<b>Response</b>
```json
{
    "id": "691b971082ec3392862eb269",
    "status": "completed",
    "spreadsheet_id": "1W4uHjftoO5S3jWJWpR9oH186KrwT2I8m7xFCzXpPecM",
    "restaurant_name": "testname",
    "menu_id": "691b971214689aba74927286",
    "retry_count": 0,
    "created_at": "2025-11-17T21:43:44.453Z",
    "updated_at": "2025-11-17T21:43:46.204Z"
}
```
<h4>GET localhost:8080/api/v1/menu/{menu_id}</h4>

<b>Response</b>
```json
{
    {
    "id": "691b971214689aba74927286",
    "name": "testname",
    "restaurant_id": "123",
    "products": [
        {
            "ext_id": "1001010",
            "name": "Комбо 1",
            "is_combo": true,
            "status": "available",
            "price": 1000,
            "description": "",
            "attribute_groups": [
                {
                    "ext_id": "100100100",
                    "name": "Атрибут группа 1",
                    "min": 1,
                    "max": 1,
                    "attributes": [
                        {
                            "ext_id": "101",
                            "name": "Атрибут 1",
                            "price": 950,
                            "min": 0,
                            "max": 1
                        }
                    ]
                },
            ]
        },
        ...
    ],
    "attribute_groups": [
        {
            "ext_id": "100100100",
            "name": "Атрибут группа 1",
            "min": 1,
            "max": 1,
            "attributes": [
                {
                    "ext_id": "101",
                    "name": "Атрибут 1",
                    "price": 950,
                    "min": 0,
                    "max": 1
                }
            ]
        },
        ...
    ],
    "attributes": [
        {
            "ext_id": "101",
            "name": "Атрибут 1",
            "price": 950,
            "min": 0,
            "max": 1
        },
        ...
    ]
}
```

<h4>PATCH localhost:8080/api/v1/products/{product_id}/status</h4>

<b>Request</b>
```json
{
    "status" : "not_available",
    "menu_id" : "691b8d0ef014d40f91222d15",
    "reason" : "out_of_stock"
}
```
<b>Response</b>
```json
{
    "message": "Status update queued",
    "success": true
}
```


<h4>GET localhost:8080/api/v1/health</h4>

<b>Response</b>
```json
{
    "services": {
        "database": "healthy",
        "queue": "healthy"
    },
    "status": "healthy",
    "timestamp": "2025-11-17T21:54:16.995297096Z"
}
```