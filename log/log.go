package log

import (
	"time"
)

type LogType = string

const (
	Info  LogType = "Info"
	Warn  LogType = "Warn"
	Error LogType = "Error"
	Debug LogType = "Debug"
)

type Log struct {
	Service string
	Time    time.Time
	Type    LogType `json:"type"`
	Msg     string  `json:"message"`
}
