package routers

import (
	"n9e-callback/internal/config"
	"n9e-callback/internal/handler/voice"
	"n9e-callback/internal/handler/wecom"
	"n9e-callback/internal/middleware/metrics"
	"n9e-callback/internal/utils/zaplog"
	"time"

	"github.com/gofiber/contrib/fiberzap/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func InitRouter() *fiber.App {
	// 初始化路由
	app := fiber.New(fiber.Config{
		AppName:               config.FiberConfig.AppName,
		ReadTimeout:           config.FiberConfig.ReadTimeout * time.Microsecond,
		WriteTimeout:          config.FiberConfig.WriteTimeout * time.Microsecond,
		IdleTimeout:           config.FiberConfig.IdleTimeout * time.Microsecond,
		BodyLimit:             config.FiberConfig.BodyLimit,
		Concurrency:           config.FiberConfig.Concurrency,
		DisableStartupMessage: true,
		DisableKeepalive:      config.FiberConfig.DisableKeepalive,
	})
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	if config.CorsConfig.Enabled {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     config.CorsConfig.AllowOrigins,
			AllowMethods:     config.CorsConfig.AllowMethods,
			AllowHeaders:     config.CorsConfig.AllowHeaders,
			AllowCredentials: config.CorsConfig.AllowCredentials,
			ExposeHeaders:    config.CorsConfig.ExposeHeaders,
			MaxAge:           config.CorsConfig.MaxAge,
		}))
	}

	metrics := metrics.New("n9e-callback")
	metrics.RegisterAt(app, "/metrics")
	metrics.SetSkipPaths([]string{"/ping"})
	metrics.SetIgnoreStatusCodes([]int{401, 403})
	app.Use(metrics.Middleware)

	app.Use(healthcheck.New(healthcheck.Config{
		LivenessEndpoint:  "/live",
		ReadinessEndpoint: "/ready",
	}))

	app.Use(requestid.New(requestid.Config{}))
	logConfig := fiberzap.Config{
		Fields: []string{"latency", "status", "method", "path", "ip", "ips", "host", "url", "queryParams", "requestId"},
		Logger: zaplog.Logger.Logger(),
	}
	app.Use(fiberzap.New(logConfig))
	routers := app.Group("/api/v1")

	wecomRouters := routers.Group("/wecom")
	{
		wecomRouters.Post("", wecom.Send)
	}

	voiceRouters := routers.Group("/voice")
	{
		voiceRouters.Post("", voice.Send)
	}

	return app
}
