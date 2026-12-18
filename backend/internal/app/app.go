package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"golang.org/x/time/rate"

	"backend/internal/config"
	"backend/internal/modules/health"
	"backend/pkg/database"
	"backend/pkg/logger"
	"backend/pkg/respond"
	"backend/pkg/validation"
)

type App struct {
	Router  *echo.Echo
	Modules []string
}

// NewApp initializes the Echo router, middlewares, error handler, and modular monolith routes.
func NewApp(db *sqlx.DB) *App {
	router := echo.New()
	router.HideBanner = true
	router.HidePort = true
	router.Validator = validation.NewValidator()
	router.HTTPErrorHandler = customHTTPErrorHandler

	app := &App{
		Router: router,
	}

	app.setupMiddlewares()
	app.setupRoutes(db)

	return app
}

// Run starts the HTTP server with strict timeouts and handles graceful shutdown
// on SIGINT/SIGTERM so in-flight requests finish safely.
func (a *App) Run() {
	port := config.Envs.AppPort

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           a.Router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Log.Info("🚀 Starting backend server",
			zap.String("app", config.Envs.AppName),
			zap.String("env", config.Envs.AppEnv),
			zap.String("port", port),
		)
		if err := a.Router.StartServer(srv); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Log.Fatal("❌ FATAL: Server crashed", zap.Error(err))
		}
	}()

	<-ctx.Done()
	logger.Log.Info("🛑 Shutdown signal received, draining active connections...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.Router.Shutdown(shutdownCtx); err != nil {
		logger.Log.Error("Graceful shutdown failed", zap.Error(err))
	}
	database.Close()
	logger.Close()
}

func (a *App) setupMiddlewares() {
	a.Router.Use(middleware.RequestID())
	a.Router.Use(middleware.Recover())
	a.Router.Use(middleware.Secure())
	a.Router.Use(middleware.BodyLimit("2M"))

	// Bounded in-memory rate limiter (30 req/s, burst 60, auto-evicts idle IPs every 3m).
	a.Router.Use(middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
			Rate:      rate.Limit(30),
			Burst:     60,
			ExpiresIn: 3 * time.Minute,
		}),
	}))

	a.Router.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     config.Envs.CORSAllowedOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, echo.HeaderXRequestID},
		AllowCredentials: true,
		MaxAge:           3600,
	}))

	a.Router.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogRequestID: true,
		LogStatus:    true,
		LogURI:       true,
		LogMethod:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			logger.Log.Info("http_request",
				zap.String("request_id", v.RequestID),
				zap.String("method", v.Method),
				zap.String("uri", v.URI),
				zap.Int("status", v.Status),
				zap.Duration("latency", v.Latency),
				zap.String("ip", v.RemoteIP),
			)
			return nil
		},
	}))
}

func (a *App) setupRoutes(db *sqlx.DB) {
	a.Modules = []string{"health"}

	a.Router.GET("/ping", func(c echo.Context) error {
		return respond.Success(c, "Backend Template is running! 🚀", map[string]string{
			"version": config.Envs.AppVersion,
		})
	})

	a.Router.GET("/api/v1", func(c echo.Context) error {
		return respond.Success(c, config.Envs.AppName+" API", map[string]any{
			"name":    config.Envs.AppName + " API",
			"version": config.Envs.AppVersion,
			"message": "Modular monolith API is ready",
			"modules": a.Modules,
		})
	})

	healthRepo := health.NewRepository(db)
	healthService := health.NewService(healthRepo)
	healthHandler := health.NewHandler(healthService)
	healthHandler.RegisterRoutes(a.Router)

	logger.Log.Info("✅ All modules wired", zap.Strings("modules", a.Modules))
}

func customHTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		fields := make(map[string]string, len(valErrs))
		for _, fe := range valErrs {
			fields[fe.Field()] = fe.Tag()
		}
		_ = respond.ValidationError(c, "Validation failed", fields)
		return
	}

	statusCode := http.StatusInternalServerError
	message := "internal server error"

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		statusCode = httpErr.Code
		if httpErr.Message != nil {
			message = fmt.Sprint(httpErr.Message)
		} else {
			message = http.StatusText(statusCode)
		}
	}

	code := strings.ToUpper(strings.ReplaceAll(http.StatusText(statusCode), " ", "_"))
	if code == "" {
		code = "INTERNAL_ERROR"
	}

	if statusCode >= http.StatusInternalServerError {
		logger.Log.Error("http_error",
			zap.Int("status", statusCode),
			zap.String("uri", c.Request().RequestURI),
			zap.Error(err),
		)
	}

	_ = c.JSON(statusCode, respond.BaseResponse{
		Success: false,
		Error: &respond.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
