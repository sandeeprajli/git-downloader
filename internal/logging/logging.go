package logging

import (
	"log"
	"strings"

	"go.uber.org/zap"
)

// Printf is a wrapper around Printf which detects if Fx is logging Errors and forwards to Errorf
// otherwise it forwards to Infof
func (l *FxPrinter) Printf(line string, args ...interface{}) {
	if strings.HasPrefix(line, "[Fx] ERROR") {
		l.logger.Sugar().Fatalf(line, args...)
	} else {
		l.logger.Sugar().Infof(line, args...)
	}
}

// CreateLogger creates a global Zap logger to use
func CreateLogger() *zap.Logger {
	config := zap.NewProductionConfig()

	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stdout"}
	zapLogger, err := config.Build()

	if err != nil {
		log.Fatal(err)
	}

	return zapLogger
}

// CreateDevelopmentLogger -
func CreateDevelopmentLogger() *zap.Logger {
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Panic(err)
	}

	return logger
}

// FxPrinter is a wrapper around zap.Logger which can be used by Fx
type FxPrinter struct {
	logger *zap.Logger
}

// CreatePrinter takes a zap logger and creates a stdout printer for Fx
func CreatePrinter(logger *zap.Logger) *FxPrinter {
	return &FxPrinter{logger}
}
