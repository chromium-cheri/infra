package logger

import (
	"fmt"
	"log"
)

type Logger struct {
	*log.Logger
	DebugLogger *log.Logger
}

func (l *Logger) Debug(v ...interface{}) {
	if l.DebugLogger != nil {
		l.DebugLogger.Output(3, fmt.Sprint(v...))
	}
}

func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.DebugLogger != nil {
		l.DebugLogger.Output(3, fmt.Sprintf(format, v...))
	}
}

func (l *Logger) Debugln(v ...interface{}) {
	if l.DebugLogger != nil {
		l.DebugLogger.Output(3, fmt.Sprint(v...))
	}
}
