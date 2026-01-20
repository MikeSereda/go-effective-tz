package logger

import (
	"io"
	"log"
	"mikesereda/go-gin/internal/config"
	"os"
)

type Logger struct {
	*log.Logger
}

func New(config *config.Config) *Logger {
	var writers []io.Writer
	writers = append(writers, os.Stdout)
	if config.LogFilePath != "" {
		file, err := os.OpenFile(config.LogFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			writers = append(writers, file)
		} else {
			log.Printf("WARN: не удалось открыть/создать файл логов %s: %v", config.LogFilePath, err)
		}
	}
	multiWriter := io.MultiWriter(writers...)
	return &Logger{log.New(multiWriter, "[APP] ", log.LstdFlags)}
}

func (l *Logger) Info (msg string, place string) {
	l.Printf("[INFO] %s at %s\n", msg, place)
}

func (l *Logger) Error (errMsg string, place string) {
	l.Printf("[ERROR] %s at %s\n", errMsg, place)
}