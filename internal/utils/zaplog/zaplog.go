package zaplog

import (
	"n9e-callback/internal/config"

	"github.com/gofiber/contrib/fiberzap/v2"
	fiberlog "github.com/gofiber/fiber/v2/log"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Logger *fiberzap.LoggerConfig

func NewLogger() {
	logger := fiberzap.LoggerConfigDefault
	logger.SetLogger = nil
	level := setLevel(viper.GetString("server.log.level"))
	logger.SetLevel(level)

	infoWriter := &lumberjack.Logger{
		Filename:   config.LogConfig.AccessPath,
		MaxSize:    config.LogConfig.MaxSize,
		MaxAge:     config.LogConfig.MaxAge,
		MaxBackups: config.LogConfig.MaxBackups,
		LocalTime:  config.LogConfig.LocalTime,
		Compress:   config.LogConfig.Compress,
	}
	errorWriter := &lumberjack.Logger{
		Filename:   config.LogConfig.ErrorPath,
		MaxSize:    config.LogConfig.MaxSize,
		MaxAge:     config.LogConfig.MaxAge,
		MaxBackups: config.LogConfig.MaxBackups,
		LocalTime:  config.LogConfig.LocalTime,
		Compress:   config.LogConfig.Compress,
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoder := zapcore.NewConsoleEncoder(encoderConfig)
	if config.LogConfig.JsonFormat {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	infoLevel := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl >= zapcore.InfoLevel && lvl < zapcore.ErrorLevel
	})
	errorLevel := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl >= zapcore.ErrorLevel
	})

	infoWriteSyncer := zapcore.AddSync(infoWriter)
	errorWriteSyncer := zapcore.AddSync(errorWriter)

	infoCoreConfig := fiberzap.CoreConfig{
		Encoder:      encoder,
		WriteSyncer:  infoWriteSyncer,
		LevelEncoder: infoLevel,
	}
	errorCoreConfig := fiberzap.CoreConfig{
		Encoder:      encoder,
		WriteSyncer:  errorWriteSyncer,
		LevelEncoder: errorLevel,
	}
	coreConfigs := []fiberzap.CoreConfig{
		infoCoreConfig,
		errorCoreConfig,
	}

	logger.CoreConfigs = coreConfigs
	Logger = fiberzap.NewLogger(logger)
}

func setLevel(level string) fiberlog.Level {
	if level == "" {
		level = "info"
	}

	switch level {
	case "debug":
		return fiberlog.LevelDebug
	case "info":
		return fiberlog.LevelInfo
	case "warn":
		return fiberlog.LevelWarn
	case "error":
		return fiberlog.LevelError
	case "fatal":
		return fiberlog.LevelFatal
	case "panic":
		return fiberlog.LevelPanic
	default:
		return fiberlog.LevelInfo
	}

}
