package logger

import (
	"github.com/sirupsen/logrus"
)

type LogrusAdapter struct {
	logger *logrus.Logger
}

func NewLogrusAdapter() *LogrusAdapter {
	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		FullTimestamp:   true,
		ForceColors:     true,
	})
	return &LogrusAdapter{logger: logger}
}

func (l *LogrusAdapter) Info(message string) {
	l.logger.Info(message)
}

func (l *LogrusAdapter) Warn(message string) {
	l.logger.Warn(message)
}

func (l *LogrusAdapter) Error(message string) {
	l.logger.Error(message)
}
