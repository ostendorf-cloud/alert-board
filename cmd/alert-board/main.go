// SPDX-License-Identifier: Elastic-2.0

// Command alert-board is the API server: `serve`, `migrate`, `healthcheck` and `version`.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	ai "github.com/ostendorf-cloud/ai-go"
	"go.opentelemetry.io/otel"

	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/config"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/dbwait"
	"github.com/ostendorf-cloud/alert-board/internal/events"
	"github.com/ostendorf-cloud/alert-board/internal/github"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/httpserver"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/mail"
	"github.com/ostendorf-cloud/alert-board/internal/metrics"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
	"github.com/ostendorf-cloud/alert-board/internal/seal"
	"github.com/ostendorf-cloud/alert-board/internal/telemetry"
	"github.com/ostendorf-cloud/alert-board/internal/ticket"
	"github.com/ostendorf-cloud/alert-board/internal/windkraft"
	"github.com/ostendorf-cloud/alert-board/internal/worker"
)

// Set by the linker: -X main.version=... -X main.revision=...
var (
	version  = "dev"
	revision = "unknown"
)

const (
	program = "alert-board"
	usage   = "usage: " + program + " <serve|migrate [" + activateFlag + "]|healthcheck|version|--version>"
	// activateFlag moves the users of a version before the shared accounts, once.
	activateFlag = "--activate-accounts"
)

// versionLine is what `version` and `--version` print.
func versionLine() string { return fmt.Sprintf("%s %s (%s)", program, version, revision) }

// say prints one line. A failed write to the terminal has nowhere to go.
func say(w io.Writer, line string) { _, _ = fmt.Fprintln(w, line) }

func main() {
	os.Exit(run(os.Args[1:], os.LookupEnv, os.Stdout, os.Stderr))
}

func run(args []string, getenv config.Getenv, stdout, stderr io.Writer) int {
	activate := len(args) == 2 && args[0] == "migrate" && args[1] == activateFlag
	if len(args) != 1 && !activate {
		say(stderr, usage)
		return 2
	}
	command := args[0]
	if command == "--version" {
		command = "version"
	}
	switch command {
	case "serve", "migrate", "healthcheck", "version":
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
	if err := execute(ctx, command, activate, getenv, stdout); err != nil {
		logger.ErrorContext(ctx, "command failed", "command", command, "error", err)
		return 1
	}
	return 0
}

// flushTimeout is how long the last export over OTLP may take. It fits into the time a pod has
// left after the drain delay and the shutdown of the server.
const flushTimeout = 3 * time.Second

// accountInterval is how often expired sessions and accepted deletions are cleaned up.
const accountInterval = time.Minute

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

func execute(ctx context.Context, command string, activate bool, getenv config.Getenv, stdout io.Writer) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	if command == "healthcheck" {
		return httpserver.HealthcheckWithin(ctx, cfg.ListenAddr, healthcheckWait(getenv))
	}

	logger := slog.New(telemetry.NewLogHandler(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))
	if command == "migrate" {
		database, err := config.LoadDatabase(getenv)
		if err != nil {
			return err
		}
		return db.Install(ctx, database.URL.Reveal(), database.RuntimeRole, activate, logger, db.WithWait(dbwait.Default(database.Wait, logger)))
	}
	service, err := config.LoadService(getenv)
	if err != nil {
		return err
	}
	logger.InfoContext(ctx, "starting", "version", version, "revision", revision)
	return serve(ctx, logger, getenv, cfg, service)
}

// flush sends the last telemetry. A failure does not change how the process ends.
func flush(ctx context.Context, logger *slog.Logger, shutdown func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
	defer cancel()
	if err := shutdown(ctx); err != nil {
		logger.WarnContext(ctx, "telemetry flush failed", "error", err)
	}
}

func serve(ctx context.Context, logger *slog.Logger, getenv config.Getenv, cfg config.Config, service config.Service) error {
	// Without a handler a failed export is plain text on stderr.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		logger.WarnContext(ctx, "telemetry failed", "error", err)
	}))
	tel, err := telemetry.Setup(ctx, getenv, program)
	if err != nil {
		return err
	}
	defer flush(ctx, logger, tel.Shutdown)
	counters, err := metrics.New(ctx, tel.MeterProvider)
	if err != nil {
		return err
	}

	wait := dbwait.Default(service.Database.Wait, logger)
	pool, err := db.Connect(ctx, service.Database.URL.Reveal(), db.WithWait(wait))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.CheckRuntime(ctx, pool); err != nil {
		return err
	}
	if err := db.CheckActivated(ctx, pool); err != nil {
		return err
	}
	cipher, err := seal.New(service.EncryptionKey)
	if err != nil {
		return err
	}

	relay := mail.New(service.SMTP, service.AppURL, logger)
	signIn, err := auth.New(auth.Options{
		Mail: relay.Config(),
		Pool: pool, Logger: logger, Issuer: service.OIDCIssuer, ClientID: service.OIDCClientID, ClientSecret: service.OIDCClientSecret,
		ProviderName: service.OIDCName, ProviderKind: service.OIDCKind, AllowedEmails: service.AllowedEmails, AppURL: service.AppURL, RelyingParty: service.RelyingParty,
		TOTPKey: service.TOTPKey, SessionTTL: service.SessionTTL, TrustedProxyHeader: service.TrustedProxyHeader,
	})
	if err != nil {
		return err
	}
	heartbeats := heartbeat.New(pool, nil)
	messages := notify.New(notify.Options{Pool: pool, Cipher: cipher, AppURL: service.AppURL})
	bus := events.NewBus(pool, logger)
	var app *github.Client
	if service.GitHub.ClientID != "" {
		app = github.New(github.Options{Settings: service.GitHub})
	}
	tickets := ticket.New(ticket.Options{Pool: pool, Cipher: cipher, GitHub: app, Windkraft: windkraft.New(windkraft.Options{}), AppURL: service.AppURL, Logger: logger})
	locks, err := db.Connect(ctx, service.Database.URL.Reveal(), db.WithWait(wait))
	if err != nil {
		return err
	}
	defer locks.Close()
	store := ai.Postgres{Pool: pool}
	modelConfig := service.OperatorModel()
	modelConfig.AllowOwn = service.ModelPolicy.AllowOwn
	models := &judge.Models{Locks: locks, Pool: pool, Store: store, Config: modelConfig, Key: service.ModelPolicy.SealingKey, Policy: service.ModelPolicy, Admission: service.ModelAdmission(store)}
	sorting := judge.New(judge.Options{Pool: pool, Models: models, Counter: counters, Logger: logger})

	lifecycle := httpserver.NewLifecycle()
	handler := httpserver.New(httpserver.Options{ //nolint:contextcheck // The router only registers counters with a context of its own when none is given.
		Logger: logger, MeterProvider: tel.MeterProvider, Metrics: counters, Lifecycle: lifecycle,
		Pool: pool, Auth: signIn, Heartbeats: heartbeats, Notify: messages, Events: bus, Tickets: tickets,
		PublicURL: service.PublicURL, AppURL: service.AppURL, AllowedHosts: service.AllowedHosts,
		TrustedProxyHeader: service.TrustedProxyHeader, Models: models, Version: version,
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

	var monitor *worker.Monitor
	if service.MonitorURL != "" {
		monitor = worker.NewMonitor(service.MonitorURL)
	}
	background, stop := context.WithCancel(ctx)
	var jobs sync.WaitGroup
	if service.SMTP.Host != "" {
		for range 3 {
			jobs.Go(func() { relay.Run(background) })
		}
	}
	jobs.Go(func() { bus.Run(background) })
	jobs.Go(func() { signIn.Run(background, accountInterval) })
	jobs.Go(func() {
		worker.Run(background, logger, pool, heartbeats, messages, counters, sorting, service.SummaryTime, monitor, func(ctx context.Context) error { return tickets.DispatchDue(ctx, models) })
	})
	// The jobs end before the pool closes.
	defer jobs.Wait()
	defer stop()

	return httpserver.Run(ctx, logger, cfg.ShutdownTimeout, cfg.ShutdownDrainDelay, lifecycle, api, metricsServer)
}
