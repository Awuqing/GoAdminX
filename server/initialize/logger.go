package initialize

import (
	"os"

	"admin-server/global"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"github.com/natefinch/lumberjack"
)

// InitLogger 初始化日志系统：分级输出 + 文件轮转 + 控制台
func InitLogger() error {
	cfg := global.Config.Log

	// 创建日志目录
	if err := os.MkdirAll(cfg.Directory, 0755); err != nil {
		return err
	}

	// 日志级别
	level := zap.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zap.DebugLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	}

	// 编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var encoder zapcore.Encoder
	if cfg.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	maxSize := cfg.MaxSize
	if maxSize <= 0 {
		maxSize = 100
	}
	maxBackups := cfg.MaxBackups
	if maxBackups <= 0 {
		maxBackups = 5
	}
	maxAge := cfg.MaxAge
	if maxAge <= 0 {
		maxAge = 30
	}

	// Info 级别日志文件 (lumberjack 轮转)
	infoWriter := &lumberjack.Logger{
		Filename:   cfg.Directory + "/info.log",
		MaxSize:    maxSize,
		MaxBackups: maxBackups,
		MaxAge:     maxAge,
		Compress:   cfg.Compress,
		LocalTime:  true,
	}

	// Error 级别日志文件
	errorWriter := &lumberjack.Logger{
		Filename:   cfg.Directory + "/error.log",
		MaxSize:    maxSize,
		MaxBackups: maxBackups,
		MaxAge:     maxAge,
		Compress:   cfg.Compress,
		LocalTime:  true,
	}

	// 多核心：控制台 + info文件 + error文件
	cores := []zapcore.Core{
		// 控制台输出
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			level,
		),
		// Info 文件
		zapcore.NewCore(
			encoder,
			zapcore.AddSync(infoWriter),
			level,
		),
		// Error 文件 (仅 Error 及以上)
		zapcore.NewCore(
			encoder,
			zapcore.AddSync(errorWriter),
			zap.ErrorLevel,
		),
	}

	logger := zap.New(
		zapcore.NewTee(cores...),
		zap.AddCaller(),
		zap.AddCallerSkip(0),
	)

	global.Logger = logger
	return nil
}
