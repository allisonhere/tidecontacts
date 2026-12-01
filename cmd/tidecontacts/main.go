package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/allisonhere/tidecontacts/internal/cli"
	"github.com/allisonhere/tidecontacts/internal/config"
	"github.com/allisonhere/tidecontacts/internal/connector/tidemail"
	"github.com/allisonhere/tidecontacts/internal/demo"
	"github.com/allisonhere/tidecontacts/internal/diagnostics"
	"github.com/allisonhere/tidecontacts/internal/domain"
	"github.com/allisonhere/tidecontacts/internal/ext"
	"github.com/allisonhere/tidecontacts/internal/ext/observe"
	"github.com/allisonhere/tidecontacts/internal/storage/sqlite"
	"github.com/allisonhere/tidecontacts/internal/tui"
	"github.com/allisonhere/tidecontacts/internal/version"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/term"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

// restartTarget is set when an in-app update asked to start the new version.
// It is acted on after run has closed the store and the terminal.
var restartTarget string

func main() {
	err := run()
	if err == nil && restartTarget != "" {
		err = restart(restartTarget)
	}
	if err != nil {
		var commandError *cli.Error
		if errors.As(err, &commandError) {
			os.Exit(commandError.ExitCode)
		}
		if errors.As(err, &errDue{}) {
			os.Exit(3)
		}
		fmt.Fprintln(os.Stderr, "tidecontacts:", err)
		os.Exit(1)
	}
}
func run() (result error) {
	if cli.IsMCPServe(os.Args[1:]) {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		return cli.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	}
	if cli.Handles(os.Args[1:]) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		return cli.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	}
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "TideContacts: no subcommand opens the terminal UI.")
		flag.PrintDefaults()
		fmt.Fprint(os.Stderr, "\n"+cli.Help)
	}

	demoMode := flag.Bool("demo", false, "open isolated fictional demo data")
	demoReset := flag.Bool("demo-reset", false, "reset and open the demo profile")
	syncMail := flag.String("sync-tidemail", "", "import email activity from an absolute TideMail cache path (read-only)")
	mailStatus := flag.Bool("tidemail-status", false, "show the last successful TideMail sync")
	check := flag.Bool("check", false, "initialize and check configuration/database without a terminal")
	showVersion := flag.Bool("version", false, "show version")
	due := flag.Bool("due", false, "print reminders, follow-ups and commitments that are due, then exit (status 3 when something is due)")
	notify := flag.Bool("notify", false, "send each newly due reminder to the desktop notification service once, then exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("tidecontacts", version.Current())
		return nil
	}
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	paths, err := config.Resolve()
	if err != nil {
		return err
	}
	if *demoMode || *demoReset {
		if *syncMail != "" || *notify {
			return fmt.Errorf("live sync and notifications are disabled in demo mode")
		}
		if *demoReset {
			if err := demo.Reset(paths); err != nil {
				return err
			}
		}
		paths = demo.Paths(paths)
	}
	if *syncMail != "" || *mailStatus {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		store, e := sqlite.Open(ctx, paths.Database)
		if e != nil {
			return e
		}
		defer store.Close()
		if *syncMail != "" {
			result, e := tidemail.Sync(ctx, *syncMail, store)
			if e != nil {
				return e
			}
			fmt.Printf("TideMail: imported/updated %d, skipped %d; last synced %s\n", result.Imported, result.Skipped, result.LastSynced)
			return nil
		}
		last, e := store.Get(ctx, "tidemail-last-synced")
		if e != nil {
			return e
		}
		if last == "" {
			last = "never"
		}
		fmt.Println("TideMail last synced:", last)
		return nil
	}
	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) && os.Getenv("TERM") != "dumb" && os.Getenv("TERM") != ""
	if *due || *notify {
		return report(paths.Database, *notify)
	}
	if !*check && !interactive {
		fmt.Println("TideContacts Phase 3 — run in an interactive terminal, or use --check, --due or --notify.")
		return nil
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup
	var store *sqlite.Store
	var extensions *ext.Manager
	var logFile *os.File
	var logger *slog.Logger
	load := func() tea.Msg {
		defer wg.Done()
		c, e := config.Load(paths.Config)
		if e != nil {
			return tui.Ready{Err: e}
		}
		c.Demo = *demoMode || *demoReset
		logger, logFile, e = diagnostics.Open(paths.Log, c.LogLevel)
		if e != nil {
			return tui.Ready{Err: e}
		}
		logger.Info("starting", "database", paths.Database)
		store, e = sqlite.Open(ctx, paths.Database)
		if e != nil {
			return tui.Ready{Err: e}
		}
		if c.Demo {
			if e := demo.Seed(ctx, store); e != nil {
				return tui.Ready{Err: e}
			}
		}
		raw, e := store.Get(ctx, "pane-widths")
		if e != nil {
			return tui.Ready{Err: e}
		}
		var prefs tui.Preferences
		if raw != "" {
			if e = json.Unmarshal([]byte(raw), &prefs); e != nil {
				return tui.Ready{Err: fmt.Errorf("invalid saved preferences: %w", e)}
			}
			c.Layout.Left, c.Layout.Right = prefs.Left, prefs.Right
			if prefs.Theme != "" && config.ValidTheme(prefs.Theme) {
				c.Theme = prefs.Theme
			}
			if prefs.Density != "" {
				c.Density = prefs.Density
			}
			if prefs.DefaultWorkspace != "" {
				c.DefaultWorkspace = prefs.DefaultWorkspace
			}
			if prefs.Mouse != nil {
				c.Mouse = *prefs.Mouse
			}
			if prefs.UpdateCheck != nil {
				c.Updates.CheckOnStartup = *prefs.UpdateCheck
			}
			if e = c.Validate(); e != nil {
				return tui.Ready{Err: e}
			}
		}
		// Extensions are optional. Discovery only reads manifests; enabled
		// extensions are activated in the background and can never block startup.
		bus := ext.NewBus()
		observed := observe.Wrap(store, bus, "ui")
		dir, data, state := ext.PathsFor(paths.Config, paths.Database)
		prov, notice := ext.ProviderFromEnv()
		extensions = ext.New(ext.Options{Dir: dir, DataDir: data, StateFile: state, Repo: observed, Bus: bus, Logger: logger, Entitlements: prov, Notice: notice})
		if e = extensions.Discover(ctx); e != nil {
			logger.Warn("extension discovery failed", "error", e)
		} else {
			extensions.Start()
		}
		return tui.Ready{Config: c, Preferences: prefs, Repo: observed, MCP: store, Context: ctx, Extensions: extensions, Version: version.Current()}
	}
	wg.Add(1)
	// Start once before Run: quitting during initialization still joins and closes resources.
	loaded := make(chan tea.Msg, 1)
	go func() { loaded <- load() }()
	defer func() {
		cancel()
		wg.Wait()
		if extensions != nil {
			extensions.Close() // reaps extension processes before the store closes
		}
		if store != nil {
			result = errors.Join(result, store.Close())
		}
		if logger != nil {
			logger.Info("shutdown", "error", result)
		}
		if logFile != nil {
			result = errors.Join(result, logFile.Close())
		}
	}()
	if *check {
		ready := (<-loaded).(tui.Ready)
		if ready.Err != nil {
			return ready.Err
		}
		fmt.Printf("Configuration OK: %s\nSQLite OK: %s\nLog: %s\n", paths.Config, paths.Database, paths.Log)
		return nil
	}
	// Enable mouse only after async configuration is available via a Tea command.
	startup := func() tea.Msg { return <-loaded }
	model := tui.New(startup)
	p := tea.NewProgram(model, tea.WithAltScreen())
	stopHangup := handleHangup(p)
	defer stopHangup()
	final, e := p.Run()
	if e != nil {
		return e
	}
	m, ok := final.(tui.Model)
	if !ok {
		return fmt.Errorf("unexpected final application state")
	}
	if m.Err != nil {
		return m.Err
	}
	cancel()
	wg.Wait()
	if store != nil && m.IsReady() {
		saveCtx, done := context.WithTimeout(context.Background(), 6*time.Second)
		defer done()
		data, e := json.Marshal(m.Preferences())
		if e != nil {
			return e
		}
		if e = store.Put(saveCtx, "pane-widths", string(data)); e != nil {
			return fmt.Errorf("save preferences: %w", e)
		}
	}
	restartTarget = m.RestartTarget()
	return nil
}

// errDue makes --due usable in shell conditions without being reported as a failure.
type errDue struct{}

func (errDue) Error() string { return "items are due" }

// report implements --due and --notify. TideContacts has no background process: these
// flags exist so the operating system's own scheduler (a systemd user timer, cron or
// launchd) can ask a short-lived process what is due. Nothing is sent anywhere unless
// --notify is passed, and then only to the local desktop notification service.
func report(database string, notify bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := sqlite.Open(ctx, database)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()
	if notify {
		reminders, err := store.Reminders(ctx, true)
		if err != nil {
			return err
		}
		sent := map[string]string{}
		if raw, _ := store.Get(ctx, "notified"); raw != "" {
			_ = json.Unmarshal([]byte(raw), &sent)
		}
		current := map[string]string{}
		for _, r := range reminders {
			stamp := r.Due().UTC().Format(time.RFC3339)
			current[r.ID] = stamp
			if sent[r.ID] == stamp {
				continue // already announced for this occurrence
			}
			if err := desktopNotify("TideContacts reminder", r.Title); err != nil {
				return fmt.Errorf("desktop notification failed: %w", err)
			}
		}
		data, _ := json.Marshal(current)
		return store.Put(ctx, "notified", string(data))
	}
	items, err := store.Inbox(ctx)
	if err != nil {
		return err
	}
	count := 0
	for _, it := range items {
		if it.Urgency >= 2 && it.Status == "open" {
			count++
			fmt.Printf("%-20s %s — %s\n", domain.InboxKinds[it.Kind], it.Title, it.Reason)
		}
	}
	if count == 0 {
		fmt.Println("Nothing is due.")
		return nil
	}
	return errDue{}
}

func desktopNotify(title, body string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("osascript", "-e", fmt.Sprintf("display notification %q with title %q", body, title)).Run()
	case "windows":
		return fmt.Errorf("no notification helper on Windows; schedule --due instead")
	}
	return exec.Command("notify-send", "--app-name=TideContacts", title, body).Run()
}
