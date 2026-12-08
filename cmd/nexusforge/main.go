package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/niknight1403/Nexusforge/internal/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	addr := os.Getenv("NEXUSFORGE_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if err := server.ListenContext(ctx, addr); err != nil {
		log.Fatal(err)
	}
}
