// SPDX-License-Identifier: Elastic-2.0

// Command alert-board is the API server: `serve`, `healthcheck` and `version`.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"

	"github.com/ostendorf-cloud/alert-board/internal/config"
	"github.com/ostendorf-cloud/alert-board/internal/hello"
	"github.com/ostendorf-cloud/alert-board/internal/httpserver"
	"github.com/ostendorf-cloud/alert-board/internal/telemetry"
)

// Set by the linker: -X main.version=... -X main.revision=...
var (
	version  = "dev"
	revision = "unknown"
)

const (
	program = "alert-board"
	usage   = "usage: " + program + " <serve|healthcheck|version|--version>"
)

// versionLine is what `version` and `--version` print.
func versionLine() string { return fmt.Sprintf("%s %s (%s)", program, version, revision) }

// say prints one line. A failed write to the terminal has nowhere to go.
func say(w io.Writer, line string) { _, _ = fmt.Fprintln(w, line) }

func main() {
	os.Exit(run(os.Args[1:], os.LookupEnv, os.Stdout, os.Stderr))
}

func run(args []string, getenv config.Getenv, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		say(stderr, usage)
		return 2
	}
	command := args[0]
	if command == "--version" {
		command = "version"
	}
	switch command {
	case "serve", "healthcheck", "version":
	default:
		say(stderr, usage)
		return 2
	}
	if command == "version" {
		say(stdout, versionLine())
		return 0
	}

	// The first signal starts a clean shutdown. After it the default action is back, so a second
	// signal ends the process at once.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()

	logger := slog.New(slog.NewJSONHandler(stdout, nil))
	if err := execute(ctx, command, getenv, stdout); err != nil {
		logger.ErrorContext(ctx, "command failed", "command", command, "error", err)
		return 1
	}
	return 0
}

// flushTimeout is how long the last export over OTLP may take. It fits into the time a pod has
// left after the drain delay and the shutdown of the server.
const flushTimeout = 3 * time.Second

// healthcheckWait is how long `healthcheck` tries again, from API_HEALTHCHECK_WAIT, for example
// 15s. A missing or invalid value means no wait.
func healthcheckWait(getenv config.Getenv) time.Duration {
	value, _ := getenv(config.Prefix + "HEALTHCHECK_WAIT")
	wait, err := time.ParseDuration(value)
	if err != nil || wait < 0 {
		return 0
	}
	return wait
}

func execute(ctx context.Context, command string, getenv config.Getenv, stdout io.Writer) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	if command == "healthcheck" {
		return httpserver.HealthcheckWithin(ctx, cfg.ListenAddr, healthcheckWait(getenv))
	}

	logger := slog.New(telemetry.NewLogHandler(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))
	logger.InfoContext(ctx, "starting", "version", version, "revision", revision)
	return serve(ctx, logger, getenv, cfg)
}

// flush sends the last telemetry. A failure does not change how the process ends.
func flush(ctx context.Context, logger *slog.Logger, shutdown func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
	defer cancel()
	if err := shutdown(ctx); err != nil {
		logger.WarnContext(ctx, "telemetry flush failed", "error", err)
	}
}

func serve(ctx context.Context, logger *slog.Logger, getenv config.Getenv, cfg config.Config) error {
	// Without a handler a failed export is plain text on stderr.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		logger.WarnContext(ctx, "telemetry failed", "error", err)
	}))
	tel, err := telemetry.Setup(ctx, getenv, program)
	if err != nil {
		return err
	}
	defer flush(ctx, logger, tel.Shutdown)

	lifecycle := httpserver.NewLifecycle()
	handler := httpserver.New(httpserver.Options{
		Logger:        logger,
		MeterProvider: tel.MeterProvider,
		Lifecycle:     lifecycle,
		API:           hello.Handlers{},
	})

	api, err := httpserver.Listen(ctx, httpserver.NewServer(cfg.ListenAddr, handler))
	if err != nil {
		return err
	}
	metricsServer, err := httpserver.Listen(ctx, httpserver.NewMetricsServer(cfg.MetricsAddr, tel.MetricsHandler))
	if err != nil {
		_ = api.Listener.Close()
		return err
	}
	return httpserver.Run(ctx, logger, cfg.ShutdownTimeout, cfg.ShutdownDrainDelay, lifecycle, api, metricsServer)
}
