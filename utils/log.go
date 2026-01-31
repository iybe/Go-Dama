package utils

import "fmt"

type LogLevel uint8

const (
	LOG_LEVEL_INFO = iota
	LOG_LEVEL_WARN
	LOG_LEVEL_ERROR
)

type Log struct {
	active bool
	level  LogLevel
}

var logSingleInstance *Log

func GetLog() *Log {
	if logSingleInstance == nil {
		logSingleInstance = &Log{
			active: true,
			level:  LOG_LEVEL_INFO,
		}
		return logSingleInstance
	}
	return logSingleInstance
}

func (l *Log) SetActive(active bool) {
	l.active = active
}

func (l *Log) SetLevel(level LogLevel) {
	l.level = level
}

func (l *Log) Info(msg string) {
	if l.active && l.level == LOG_LEVEL_INFO {
		fmt.Printf("LOG INFO: %s\n", msg)
	}
}

func (l *Log) Warn(msg string) {
	if l.active && l.level <= LOG_LEVEL_WARN {
		fmt.Printf("LOG WARN: %s\n", msg)
	}
}

func (l *Log) Error(msg string) {
	if l.active && l.level <= LOG_LEVEL_ERROR {
		fmt.Printf("LOG ERROR: %s\n", msg)
	}
}
