package sink_test

import (
	"bytes"
	"github.com/rettenwander/loghub/log"
	"github.com/rettenwander/loghub/sink"
	"io"
	"strings"
	"sync"
	"testing"
)

func TestTerminal_Print(t *testing.T) {
	in := make(chan log.Log)
	output := bytes.NewBuffer([]byte{})

	sink := sink.NewTerminal(in, output)

	log := log.Log{
		Type: "INFO",
		Msg:  "Test",
	}

	sink.Print(log)

	data, err := io.ReadAll(output)
	if err != nil {
		t.Fatal("Error reading output")
	}

	if !strings.Contains(string(data), log.Type) {
		t.Fatalf("Output dose not contain log type")
	}

	if !strings.Contains(string(data), log.Msg) {
		t.Fatalf("Output dose not contain log message")
	}
}

func TestTerminal_Produce(t *testing.T) {
	in := make(chan log.Log)
	output := bytes.NewBuffer([]byte{})

	sink := sink.NewTerminal(in, output)

	log := log.Log{
		Type: "INFO",
		Msg:  "Test",
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		sink.Run()
	})

	in <- log
	close(in)

	wg.Wait()

	data, err := io.ReadAll(output)
	if err != nil {
		t.Fatal("Error reading output")
	}

	if !strings.Contains(string(data), log.Type) {
		t.Fatalf("Output dose not contain log type")
	}

	if !strings.Contains(string(data), log.Msg) {
		t.Fatalf("Output dose not contain log message")
	}
}

func TestTerminal_ConcurrentAccess(t *testing.T) {
	in := make(chan log.Log)
	s := sink.NewTerminal(in, io.Discard)

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			s.Print(log.Log{Type: "INFO", Msg: "test"})
		})
	}

	wg.Wait()
}
