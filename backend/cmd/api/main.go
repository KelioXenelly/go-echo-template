package main

import (
	"flag"
	"log"
	"os"

	"backend/internal/app"
	"backend/internal/config"
	"backend/pkg/database"
	"backend/pkg/logger"
)

func main() {
	envFlag := flag.String("env", "", "Environment (development, testing, production)")
	flag.Parse()
	if *envFlag != "" {
		_ = os.Setenv("APP_ENV", *envFlag)
	}

	if err := config.LoadEnv(); err != nil {
		log.Fatalf("❌ FATAL: %v\n", err)
	}
	config.LoadConfig()

	logger.InitLogger()
	defer logger.Close()

	database.ConnectPostgres()

	server := app.NewApp(database.DB)
	server.Run()
}
