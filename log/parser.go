package log

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"time"
)

type Parser struct {
	r bufio.Reader

	srvname string
}

func NewParser(s io.Reader) *Parser {
	return &Parser{
		r: *bufio.NewReader(s),
	}
}

func (p *Parser) ServiceName(name string) {
	p.srvname = name
}

func (p *Parser) Next() (Log, error) {
	log := Log{
		Time:    time.Now(),
		Service: p.srvname,
	}

	data, err := p.r.ReadBytes('\n')
	if err != nil {
		return log, err
	}

	splitIndex := bytes.Index(data, []byte(" "))
	if splitIndex == -1 {
		return log, fmt.Errorf("Log has no message")
	}

	log.Type = string(data[:splitIndex])
	log.Msg = string(data[splitIndex+1 : len(data)-1])

	if log.Msg == "" {
		return log, fmt.Errorf("Log has no message")
	}

	return log, nil
}
