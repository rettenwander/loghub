package sink

import (
	"fmt"
	"io"
	"time"

	"github.com/rettenwander/loghub/log"
)

var reset = "\033[0m"
var red = "\033[31m"
var yellow = "\033[33m"
var blue = "\033[34m"
var gray = "\033[37m"

type Terminal struct {
	out io.Writer
	in  <-chan log.Log
}

func NewTerminal(in <-chan log.Log, out io.Writer) *Terminal {
	return &Terminal{
		in:  in,
		out: out,
	}
}

func (s *Terminal) Run() {
	for log := range s.in {
		s.Print(log)
	}
}

func (s *Terminal) Print(l log.Log) {
	var t string
	switch l.Type {
	case log.Error:
		t = fmt.Sprintf("%s%s%s", red, l.Type, reset)
	case log.Warn:
		t = fmt.Sprintf("%s%s%s", yellow, l.Type, reset)
	case log.Info:
		t = fmt.Sprintf("%s%s%s", blue, l.Type, reset)
	case log.Debug:
		t = fmt.Sprintf("%s%s%s", gray, l.Type, reset)
	default:
		t = l.Type
	}

	msg := fmt.Sprintf("[%s] %s - %s %s\n", l.Time.Format(time.DateTime), l.Service, t, l.Msg)
	s.out.Write([]byte(msg))
}
