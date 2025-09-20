# ze-partner-svc

This service provides partner management features.

---

## 📦 Dependencies
- [Fiber](https://github.com/gofiber/fiber) – Web framework for Go
- [golang-migrate](https://github.com/golang-migrate/migrate) – Database migrations
- [GORM](https://gorm.io) – ORM library for Go
- [godotenv](https://github.com/joho/godotenv) – Load environment variables from `.env`
- [pq](https://github.com/lib/pq) – PostgreSQL driver for Go
- [copier](https://github.com/jinzhu/copier) – Struct copier for Go
- [uuid](https://github.com/google/uuid) - Generate & parse UUID
- [swagger](https://github.com/swaggo/swag) - Swagger

---

## 📂 Project Structure
```bash
ze-partner-svc/
├── configs/              # Application configuration
├── constants/            # Constants & enums
├── docker/               # Containerization
├── documentation/        # ERD, Sequences & Collections
├── domain/               # core business entities (models, repositories)
├── domain/               # DTO
├── infrastructure/       # Infrastructure (middleware, repository, sdk)
├── interfaces/           # Interfaces layer (handler, controller, external api)
├── migrations/           # SQL migrations
├── router/               # Routing
├── usecases/             # Business logic
├── utils/                # Utility functions
├── .env                  # Environment variables
├── .gitignore
├── go.mod
├── go.sum
├── main.go               # Application entry point
└── README.md             # Documentation
```

---

## ⚙️ Environment Configuration
The application uses an `.env` file. Example general configuration:

APP_NAME=ze_partner_svc
APP_PORT=8101
APP_BASE_PATH=ze-partner-svc
APP_PREFORK=false
APP_SERVICE_CODE="01"
APP_SERVICE_KEY="key for internal api authorization"
DB_KEY="32 character of db key"
DB_HOST=localhost
DB_PORT=5432
DB_NAME=zetya
DB_USER="encrypted value of user"
DB_PASS="encrypted value of password"
DB_POOL_IDLE=50
DB_POOL_MAX=100
DB_POOL_LIFETIME=30
DB_LOG_LEVEL=4

---

## ▶️ Running the Application
### 1. Clone Repository
```bash
git clone https://github.com/your-org/ze-partner-svc.git
```
```bash
cd ze-partner-svc
```

### 2. Setup Environment
Create a `.env` file based on the configuration above.

### 3. Run Service
```bash
go run main.go
```

### 3. Database Migration
This service using **auto** migration system. So, makesure migrations running up correctly.

---

## 🚀 API List
- `[GET]` /healthcheck
- `[GET]` /healthcheck/inspect
- `[POST]` /v1.0/partners
- `[PATCH]` /v1.0/partners/:id