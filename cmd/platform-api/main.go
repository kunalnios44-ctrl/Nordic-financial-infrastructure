
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/api"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/audit"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/auth"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/config"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/policy"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/logging"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "platform-api fatal error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	appLog := logging.New(cfg.LogLevel)
	auditLog := audit.NewLogger(appLog)

	token := strings.TrimSpace(os.Getenv("API_BEARER_TOKEN"))
	if token == "" {
		return errors.New("API_BEARER_TOKEN must be set and non-empty")
	}

	authenticator := auth.NewTokenAuthenticator(
		token,
		auth.Principal{
			ID:    "platform-operator",
			Roles: []string{"policy-reader"},
		},
	)

	rules := []policy.Rule{
		{
			ID:       "allow-operator-policy-read",
			Subject:  "platform-operator",
			Action:   "policy:read",
			Resource: "policy:*",
			Effect:   policy.EffectAllow,
		},
	}

	evaluator := policy.NewEvaluator(rules, auditLog)
	handler := api.NewHandler(evaluator)
	router := api.NewRouter(
		handler,
		authenticator,
		"policy-reader",
	)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	errCh := make(chan error, 1)

	go func() {
		appLog.Info(
			"starting platform-api server",
			"addr",
			cfg.HTTPAddr,
		)

		if err := srv.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("HTTP server: %w", err)

	case <-stop:
		appLog.Info("shutting down platform-api server")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close()
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	appLog.Info("platform-api stopped cleanly")
	return nil
}
