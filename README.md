# Go PetProject API

Простой REST API для заметок на Go с PostgreSQL, запускается через Docker Compose.

---

## 📂 Структура проекта

go-petproject/
├─ docker-compose.yml
├─ Dockerfile
├─ db-init/
│ └─ init.sql
├─ main.go
├─ go.mod
├─ go.sum
└─ README.md

yaml
Копировать код

---

## 🛠 Требования

- Docker >= 24
- Docker Compose встроенный (`docker compose`)

---

## 🚀 Быстрый старт

1. Клонируем проект:

```bash
git clone <your-repo>
cd go-petproject
Запускаем все сервисы:

bash
Копировать код
docker compose up --build
После запуска:

API будет доступно на http://localhost:8080

PostgreSQL доступен на порту 5432

🗄 Инициализация базы данных
В папке db-init/init.sql находится скрипт:

sql
Копировать код
CREATE TABLE IF NOT EXISTS notes (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
Этот скрипт автоматически выполняется при первом запуске контейнера PostgreSQL.

🔌 Endpoints
Получить все заметки
http
Копировать код
GET /notes
Ответ:

json
Копировать код
[
  {
    "id": 1,
    "title": "Test",
    "body": "Hello Go!",
    "created_at": "2025-11-26T06:49:32.91321Z"
  }
]
Создать заметку
http
Копировать код
POST /notes
Content-Type: application/json

{
  "title": "Test",
  "body": "Hello Go!"
}
Ответ:

json
Копировать код
{
  "id": 1,
  "title": "Test",
  "body": "Hello Go!",
  "created_at": "2025-11-26T06:49:32.91321Z"
}
🛑 Остановить проект
bash
Копировать код
docker compose down -v
Флаг -v удаляет все тома, чтобы база создавалась заново при следующем запуске.

⚠️ Важно
Если видите ошибку relation "notes" does not exist, удалите старый том базы и запустите проект заново:

bash
Копировать код
docker compose down -v
docker compose up --build
В продакшене рекомендуем выставить GIN_MODE=release для Go Gin сервера:

bash
Копировать код
export GIN_MODE=release
📌 Примечания
API написан на Go с использованием фреймворка Gin

База данных — PostgreSQL 15

Весь проект запускается и работает через Docker Compose без дополнительных настроек