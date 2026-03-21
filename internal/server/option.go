package server

import (
	"github.com/rettenwander/loghub/log"
)

type OptionFunc = func(opt *Option)

type Option struct {
	port      int
	publisher Publisher
}

func WihtPort(port int) OptionFunc {
	return func(opt *Option) {
		opt.port = port
	}
}

type Publisher interface {
	Publish(log.Log)
}

func WihtPublisher(p Publisher) OptionFunc {
	return func(opt *Option) {
		opt.publisher = p
	}
}

func defaultOptions() *Option {
	return &Option{
		port: 4242,
	}
}
