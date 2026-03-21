package log

import (
	"time"
)

type LogType = string

const (
	Info  LogType = "INFO"
	Warn  LogType = "WARN"
	Error LogType = "ERROR"
	Debug LogType = "DEBUG"
)

type Log struct {
	Service string
	Time    time.Time
	Type    LogType `json:"type"`
	Msg     string  `json:"message"`
}
