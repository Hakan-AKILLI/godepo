package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"godepo/internal/cli"
	"godepo/internal/config"
	"godepo/internal/inventory"
	"godepo/internal/payment"
	"godepo/internal/processor"
	"godepo/internal/storage"
)

func main() {
	if err := run(); err != nil {
		errLog := log.New(os.Stderr, "", 0)
		errLog.Printf("Hata: %v", err)
		os.Exit(1)
	}
}

func run() (retErr error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	products, err := storage.LoadProducts(cfg.ProductsFile)
	if err != nil {
		return err
	}

	store := inventory.NewMemoryStore()
	if err := store.Load(products); err != nil {
		return fmt.Errorf("ürünler belleğe yüklenemedi: %w", err)
	}

	registry := payment.NewRegistry()
	registry.Register(payment.NewCreditCard())
	registry.Register(payment.NewBankTransfer())
	registry.Register(payment.NewWallet(cfg.WalletBalance))

	logger, err := storage.NewFileLogger(cfg.LogFile)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := logger.Close(); closeErr != nil {
			retErr = errors.Join(retErr, closeErr)
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	engine := processor.NewEngine(
		store,
		registry,
		logger,
		cfg.Workers,
		cfg.QueueSize,
		cfg.Timeout,
	)

	app := cli.NewApp(cfg, store, engine, os.Stdin, os.Stdout)
	return app.Run(sigCtx)
}
