package databases

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migrationDriver "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	"github.com/rizaalifwildani/gofiber-boilerplate/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Postgres struct {
	*gorm.DB
}

func NewPostgres() *Postgres {
	log.Println("🚀 Initializing postgres...")

	log.Println("Load environtment...")
	dbHost := os.Getenv(constants.ENV_DB_HOST)
	dbPort := os.Getenv(constants.ENV_DB_PORT)
	dbKey := os.Getenv(constants.ENV_DB_KEY)
	dbUser, err := utils.Decrypt(os.Getenv(constants.ENV_DB_USER), []byte(dbKey))
	if err != nil {
		panic(fmt.Errorf("❌ invalid database user"))
	}
	dbPass, err := utils.Decrypt(os.Getenv(constants.ENV_DB_PASS), []byte(dbKey))
	if err != nil {
		panic(fmt.Errorf("❌ invalid database password"))
	}
	dbName := os.Getenv(constants.ENV_DB_NAME)
	idleConnection, err := strconv.Atoi(os.Getenv(constants.ENV_DB_POOL_IDLE))
	if err != nil {
		panic(fmt.Errorf("❌ invalid ENV_DB_POOL_IDLE data type"))
	}
	maxConnection, err := strconv.Atoi(os.Getenv(constants.ENV_DB_POOL_MAX))
	if err != nil {
		panic(fmt.Errorf("❌ invalid ENV_DB_POOL_IDLE data type"))
	}
	maxLifeTimeConnection, err := strconv.Atoi(os.Getenv(constants.ENV_DB_POOL_LIFETIME))
	if err != nil {
		panic(fmt.Errorf("❌ invalid ENV_DB_POOL_LIFETIME data type"))
	}
	logLevel, err := strconv.Atoi(os.Getenv(constants.ENV_DB_LOG_LEVEL))
	if err != nil {
		panic(fmt.Errorf("❌ invalid ENV_DB_LOG_LEVEL data type"))
	}

	log.Println("Setup log...")
	// Create custom logger
	customLogger := logger.New(
		log.New(os.Stdout, "\r\n[GORM] ", log.LstdFlags), // output to stdout
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,    // log queries slower than this
			LogLevel:                  logger.LogLevel(logLevel), // Info: print all SQLs
			IgnoreRecordNotFoundError: true,                      // ignore "record not found" errors
			Colorful:                  true,                      // colorful output
		},
	)

	log.Println("Connecting...")
	// Construct the DSN using config values
	dsn := fmt.Sprintf(
		"host=%v port=%v user=%v password=%v dbname=%v sslmode=disable TimeZone=Asia/Jakarta",
		dbHost, dbPort, dbUser, dbPass, dbName,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		// === TRANSACTION ===
		SkipDefaultTransaction: true,
		// === CACHES ===
		PrepareStmt: true,
		Logger:      customLogger,
	})
	if err != nil {
		panic(fmt.Errorf("❌ failed to connect database %v", err))
	}

	connection, err := db.DB()
	if err != nil {
		panic(fmt.Errorf("❌ failed to connect database: %v", err))
	}

	log.Println("Setup connection pooling...")
	connection.SetMaxIdleConns(idleConnection)
	connection.SetMaxOpenConns(maxConnection)
	connection.SetConnMaxLifetime(time.Minute * time.Duration(maxLifeTimeConnection))

	log.Println("✅ Postgres connected successfully")

	// === Migrator === //
	if err := runMigration(connection); err != nil {
		panic(fmt.Errorf("❌ migration failed: %v", err))
	}

	return &Postgres{DB: db}
}

func runMigration(db *sql.DB) error {
	log.Println("🚀 Initializing postgres migration...")

	log.Println("Load driver...")
	driver, err := migrationDriver.WithInstance(db, &migrationDriver.Config{})
	if err != nil {
		return fmt.Errorf("❌ error creating migration driver %v", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("❌ failed to get working directory %v", err)
	}

	log.Println("Load migrations file...")
	migrationPath := fmt.Sprintf("file://%s/migrations", filepath.ToSlash(wd))

	log.Println("Processing...")
	m, err := migrate.NewWithDatabaseInstance(
		migrationPath, // path to migration folder
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("❌ error creating migrate instance %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("❌ migration failed %v", err)
	}

	log.Println("✅ Postgres migration completed")

	return nil
}
