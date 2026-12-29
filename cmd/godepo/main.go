package main

import (
	"context"
	"fmt"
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
		// Stderr write errors cannot be recovered during process exit.
		_, _ = fmt.Fprintf(os.Stderr, "Hata: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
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
			// Stderr write errors cannot be recovered while closing resources on exit.
			_, _ = fmt.Fprintf(os.Stderr, "Uyarı: %v\n", closeErr)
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
