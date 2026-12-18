package database

import (
	"context"
	"fmt"
	"time"

	"backend/internal/config"
	"backend/pkg/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

var DB *sqlx.DB

// ConnectPostgres initializes the PostgreSQL connection pool with bounded
// lifetimes and verifies connectivity with a 5-second timeout.
func ConnectPostgres() {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s timezone=Asia/Jakarta",
		config.Envs.DBHost,
		config.Envs.DBPort,
		config.Envs.DBUser,
		config.Envs.DBPass,
		config.Envs.DBName,
		config.Envs.DBSSLMode,
	)

	var err error
	DB, err = sqlx.Connect("pgx", dsn)
	if err != nil {
		logger.Log.Fatal("❌ FATAL: Cannot connect to PostgreSQL", zap.Error(err))
	}

	maxOpen := config.Envs.DBMaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 20
	}
	maxIdle := config.Envs.DBMaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 10
	}
	maxLife := config.Envs.DBConnMaxLifetime
	if maxLife <= 0 {
		maxLife = 30 * time.Minute
	}
	maxIdleTime := config.Envs.DBConnMaxIdleTime
	if maxIdleTime <= 0 {
		maxIdleTime = 5 * time.Minute
	}

	DB.SetMaxOpenConns(maxOpen)
	DB.SetMaxIdleConns(maxIdle)
	DB.SetConnMaxLifetime(maxLife)
	DB.SetConnMaxIdleTime(maxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := DB.PingContext(ctx); err != nil {
		logger.Log.Fatal("❌ FATAL: Database is not responding to Ping", zap.Error(err))
	}

	logger.Log.Info("✅ PostgreSQL connection pool initialized successfully")
}

// Close gracefully closes the database connection pool.
func Close() {
	if DB != nil {
		if err := DB.Close(); err != nil {
			logger.Log.Error("Failed to close PostgreSQL pool", zap.Error(err))
		}
	}
}
