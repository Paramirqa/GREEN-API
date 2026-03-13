# GREEN-API
GREEN-API test task

# GREEN-API Go Test Application

Веб‑приложение на Go для тестирования методов GREEN‑API.  
Приложение предоставляет HTML страницу, через которую можно отправлять запросы к API WhatsApp и получать ответы.

Ответы методов выводятся в отдельном поле **только для чтения** на странице.

---

# Демо

Приложение задеплоено и доступно по публичному адресу:

https://green-api-production-d62a.up.railway.app/

По этому домену можно открыть веб‑интерфейс и протестировать работу методов GREEN‑API.

---

# Поддерживаемые методы API

## getSettings

Получает настройки текущего инстанса.

### Endpoint
GET /getSettings

### Описание
Возвращает параметры конфигурации инстанса WhatsApp.

---

## getStateInstance

Проверяет состояние инстанса.

### Endpoint
GET /getStateInstance

### Возможные статусы

- `notAuthorized` — WhatsApp не подключен
- `authorized` — инстанс активен
- `blocked` — инстанс заблокирован

---

## sendMessage

Отправляет текстовое сообщение.

### Endpoint
POST /sendMessage

### Параметры

| Поле | Описание |
|-----|-----|
| chatId | номер телефона (`79991234567@c.us`) |
| message | текст сообщения |

---

## sendFileByUrl

Отправляет файл по ссылке.

### Endpoint
POST /sendFileByUrl

### Параметры

| Поле | Описание |
|-----|-----|
| chatId | номер получателя |
| urlFile | ссылка на файл |
| fileName | имя файла |

---

# Требования

- Go **1.25**
- Docker (опционально)

---

# Запуск проекта локально

## 1. Клонировать репозиторий

```bash
git clone https://github.com/Paramirqa/GREEN-API.git
cd GREEN-API
```

## 2. Запустить приложение

```bash
go run main.go
```

## 3. Открыть браузер

```
http://localhost:8080
```

---

# Сборка бинарника

```bash
go build -o app main.go
./app
```

---

# Запуск через Docker

## Сборка Docker образа

```bash
docker build -t green-api-go .
```

## Запуск контейнера

```bash
docker run -p 8080:8080 green-api-go
```

После запуска приложение будет доступно по адресу:

```
http://localhost:8080
```

---

# Подключение GREEN API

1. Зарегистрироваться в личном кабинете GREEN API
2. Создать новый Instance
3. Отсканировать QR‑код через WhatsApp
4. Скопировать параметры:

```
idInstance
ApiTokenInstance
```

5. Вставить их на страницу приложения.

---

# Проверка работы

1. Нажать **getSettings**
2. Проверить статус через **getStateInstance**
3. Отправить сообщение через **sendMessage**
4. Отправить файл через **sendFileByUrl**

Ответ API будет отображён в правой части страницы.
