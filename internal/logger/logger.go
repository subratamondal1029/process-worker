package logger

import (
	"log"
	"os"
)

var (
	infoLogger  = log.New(os.Stdout, "[WORKER] [INFO] ", log.Ldate|log.Ltime)
	warnLogger  = log.New(os.Stdout, "[WORKER] [WARN] ", log.Ldate|log.Ltime)
	errorLogger = log.New(os.Stderr, "[WORKER] [ERROR] ", log.Ldate|log.Ltime)
)

func Info(msg string, args ...any) {
	infoLogger.Printf(msg, args...)
}

func Warn(msg string, args ...any) {
	warnLogger.Printf(msg, args...)
}

func Error(msg string, args ...any) {
	errorLogger.Printf(msg, args...)
}
