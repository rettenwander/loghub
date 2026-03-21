package main

import (
	"context"
	"flag"
	logger "log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/rettenwander/loghub/broadcaster"
	"github.com/rettenwander/loghub/internal/server"
	"github.com/rettenwander/loghub/log"
	"github.com/rettenwander/loghub/sink"
)

func main() {
	portPtr := flag.Int("port", 4242, "tcp port to receive logs")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		cancel()
	}()

	b := broadcaster.New[log.Log]()

	terminalIn := b.Subscribe()
	terminalSink := sink.NewTerminal(terminalIn, os.Stdout)

	srv := server.New(
		server.WihtPublisher(b),
		server.WihtPort(*portPtr),
	)

	var wg sync.WaitGroup
	wg.Go(func() {
		terminalSink.Run()
	})

	wg.Go(func() {
		logger.Printf("Server listening on port: %d", *portPtr)
		if err := srv.Run(); err != nil {
			logger.Panicf("Error starting server: %v", err)
		}
	})

	wg.Go(func() {
		<-ctx.Done()

		b.Unsubscribe(terminalIn)

		srv.Stop()
	})

	wg.Wait()
}
